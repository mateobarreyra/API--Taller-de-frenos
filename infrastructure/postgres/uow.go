package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"taller-frenos-api/domain"
	"taller-frenos-api/infrastructure/postgres/sqlc"
)

type sqlStore struct {
	q *sqlc.Queries
}

func newSQLStore(dbtx sqlc.DBTX) *sqlStore {
	return &sqlStore{q: sqlc.New(dbtx)}
}

func (s *sqlStore) Usuarios() domain.UsuarioRepository       { return &usuarioRepo{q: s.q} }
func (s *sqlStore) Repuestos() domain.RepuestoRepository     { return &repuestoRepo{q: s.q} }
func (s *sqlStore) Ordenes() domain.OrdenRepository          { return &ordenRepo{q: s.q} }
func (s *sqlStore) Caja() domain.CajaRepository              { return &cajaRepo{q: s.q} }
func (s *sqlStore) Idempotency() domain.IdempotencyRepository { return &idempotencyRepo{q: s.q} }

type SQLUnitOfWork struct {
	db    *sql.DB
	store *sqlStore
}

func NewSQLUnitOfWork(db *sql.DB) *SQLUnitOfWork {
	return &SQLUnitOfWork{
		db:    db,
		store: newSQLStore(db),
	}
}

// Store devuelve los repositorios respaldados por el pool general (sin transacción explícita).
func (u *SQLUnitOfWork) Store() domain.RepositoryProvider {
	return u.store
}

// Execute inicia una transacción SQL, inyecta repositorios ligados a tx y confirma o revierte al finalizar.
func (u *SQLUnitOfWork) Execute(ctx context.Context, fn func(store domain.RepositoryProvider) error) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error iniciando transacción: %w", err)
	}

	txStore := newSQLStore(tx)
	if err := fn(txStore); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error confirmando transacción: %w", err)
	}
	return nil
}
