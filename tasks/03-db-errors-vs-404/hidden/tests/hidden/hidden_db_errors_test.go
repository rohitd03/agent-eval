// Package hidden drives the real HTTP handler, service and database layer
// against a tiny fake Postgres server, so no Docker is needed.
package hidden

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/rohit/cdc-pipeline/internal/api/handler"
	"github.com/rohit/cdc-pipeline/internal/config"
	"github.com/rohit/cdc-pipeline/internal/db"
	"github.com/rohit/cdc-pipeline/internal/metrics"
	"github.com/rohit/cdc-pipeline/internal/model"
	"github.com/rohit/cdc-pipeline/internal/service"
	"go.uber.org/zap"
)

const (
	noRows  = "no rows"
	dbError = "db error"
	badID   = "malformed id"
	sqlCode = "53300" // too_many_connections

	orderID = "123e4567-e89b-42d3-a456-426614174000"
)

func serve(conn net.Conn, mode string) {
	defer conn.Close()
	be := pgproto3.NewBackend(conn, conn)
	for {
		msg, err := be.ReceiveStartupMessage()
		if err != nil {
			return
		}
		if _, ok := msg.(*pgproto3.StartupMessage); ok {
			break
		}
		if _, err := conn.Write([]byte("N")); err != nil { // decline TLS
			return
		}
	}
	be.Send(&pgproto3.AuthenticationOk{})
	be.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
	be.Flush()

	sql, failed := "", false
	for {
		msg, err := be.Receive()
		if err != nil {
			return
		}
		if _, isSync := msg.(*pgproto3.Sync); failed && !isSync {
			continue
		}
		switch m := msg.(type) {
		case *pgproto3.Query: // pool ping
			be.Send(&pgproto3.EmptyQueryResponse{})
			be.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
			be.Flush()
		case *pgproto3.Parse:
			if mode == dbError {
				be.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: sqlCode, Message: "too many connections"})
				failed = true
				continue
			}
			if mode == badID {
				be.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "22P02", Message: "invalid input syntax for type uuid"})
				failed = true
				continue
			}
			sql = m.Query
			be.Send(&pgproto3.ParseComplete{})
		case *pgproto3.Describe:
			if m.ObjectType == 'S' {
				oids := make([]uint32, strings.Count(sql, "$"))
				for i := range oids {
					oids[i] = 25 // text
				}
				be.Send(&pgproto3.ParameterDescription{ParameterOIDs: oids})
			}
			if strings.Contains(sql, "RETURNING") || strings.Contains(sql, "SELECT") {
				fields := make([]pgproto3.FieldDescription, 14)
				for i := range fields {
					fields[i] = pgproto3.FieldDescription{Name: []byte("c"), DataTypeOID: 25, DataTypeSize: -1}
				}
				be.Send(&pgproto3.RowDescription{Fields: fields})
			} else {
				be.Send(&pgproto3.NoData{})
			}
		case *pgproto3.Bind:
			be.Send(&pgproto3.BindComplete{})
		case *pgproto3.Execute:
			tag := strings.Fields(sql)[0] + " 0"
			be.Send(&pgproto3.CommandComplete{CommandTag: []byte(tag)})
		case *pgproto3.Close:
			be.Send(&pgproto3.CloseComplete{})
		case *pgproto3.Sync:
			failed = false
			be.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
			be.Flush()
		case *pgproto3.Terminate:
			return
		}
	}
}

func openDB(t *testing.T, mode string) *db.DB {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go serve(c, mode)
		}
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	d, err := db.NewDB(context.Background(), &config.PostgresConfig{
		Host: "127.0.0.1", Port: port, User: "u", Password: "p", DBName: "d", SSLMode: "disable", MaxConns: 2,
	}, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return d
}

// existing answers reads with a pending order and sends writes to the real
// layer, so the update statement itself is exercised.
type existing struct{ *db.DB }

func (existing) GetOrderByID(_ context.Context, id string) (*model.Order, error) {
	return &model.Order{ID: id, Status: model.StatusPending}, nil
}

func TestHiddenStatusCodes(t *testing.T) {
	want := map[string]int{noRows: http.StatusNotFound, dbError: http.StatusInternalServerError, badID: http.StatusNotFound}
	calls := []struct {
		name, method, path, body string
		orderExists              bool
	}{
		{"get", http.MethodGet, "/orders/%s", "", false},
		{"update, read step", http.MethodPut, "/orders/%s/status", `{"status":"confirmed"}`, false},
		{"update, write step", http.MethodPut, "/orders/%s/status", `{"status":"confirmed"}`, true},
		{"delete", http.MethodDelete, "/orders/%s", "", false},
	}
	for mode, code := range want {
		for _, c := range calls {
			t.Run(mode+"/"+c.name, func(t *testing.T) {
				id := orderID
				if mode == badID {
					id = "abc"
				}
				path := strings.Replace(c.path, "%s", id, 1)
				d := openDB(t, mode)
				var store db.DBInterface = d
				if c.orderExists {
					store = existing{d}
				}
				h := handler.NewOrderHandler(service.NewOrderService(store, metrics.NewMetrics(), zap.NewNop()), nil, zap.NewNop())
				r := chi.NewRouter()
				r.Get("/orders/{id}", h.GetOrderByID)
				r.Put("/orders/{id}/status", h.UpdateOrderStatus)
				r.Delete("/orders/{id}", h.DeleteOrder)
				rec := httptest.NewRecorder()
				r.ServeHTTP(rec, httptest.NewRequest(c.method, path, strings.NewReader(c.body)))
				if rec.Code != code {
					t.Errorf("status = %d, want %d, body %s", rec.Code, code, rec.Body)
				}
			})
		}
	}
}

func TestHiddenErrorChainKept(t *testing.T) {
	svc := service.NewOrderService(openDB(t, dbError), metrics.NewMetrics(), zap.NewNop())
	_, getErr := svc.GetOrderByID(context.Background(), orderID)
	_, updErr := svc.UpdateOrderStatus(context.Background(), orderID, model.StatusConfirmed)
	for name, err := range map[string]error{"get": getErr, "update": updErr, "delete": svc.DeleteOrder(context.Background(), orderID)} {
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != sqlCode {
			t.Errorf("%s: %v does not carry the Postgres error", name, err)
		}
	}
}
