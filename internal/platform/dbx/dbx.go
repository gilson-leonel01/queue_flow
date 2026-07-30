package dbx

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"
)

type DB struct{ *sql.DB }
type Tx struct{ *sql.Tx }

func Wrap(db *sql.DB) *DB { return &DB{DB: db} }

func (db *DB) GetContext(ctx context.Context, dest any, query string, args ...any) error {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	return scanCurrentRow(rows, dest)
}

func (db *DB) SelectContext(ctx context.Context, dest any, query string, args ...any) error {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	return scanRows(rows, dest)
}

func (db *DB) BeginTxx(ctx context.Context, options *sql.TxOptions) (*Tx, error) {
	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	return &Tx{Tx: tx}, nil
}

func (tx *Tx) GetContext(ctx context.Context, dest any, query string, args ...any) error {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	return scanCurrentRow(rows, dest)
}

func scanRows(rows *sql.Rows, dest any) error {
	value := reflect.ValueOf(dest)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("destination must be a non-nil pointer to slice")
	}
	slice := value.Elem()
	elementType := slice.Type().Elem()
	for rows.Next() {
		element := reflect.New(elementType)
		if err := scanCurrentRow(rows, element.Interface()); err != nil {
			return err
		}
		slice.Set(reflect.Append(slice, element.Elem()))
	}
	return rows.Err()
}

func scanCurrentRow(rows *sql.Rows, dest any) error {
	value := reflect.ValueOf(dest)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return fmt.Errorf("destination must be a non-nil pointer")
	}
	if value.Elem().Kind() != reflect.Struct {
		return rows.Scan(dest)
	}
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	fields := structFieldMap(value.Elem())
	targets := make([]any, len(columns))
	for index, column := range columns {
		field, ok := fields[strings.ToLower(column)]
		if !ok {
			var discard any
			targets[index] = &discard
			continue
		}
		targets[index] = field.Addr().Interface()
	}
	return rows.Scan(targets...)
}

func structFieldMap(value reflect.Value) map[string]reflect.Value {
	result := make(map[string]reflect.Value)
	typeOf := value.Type()
	for index := 0; index < value.NumField(); index++ {
		fieldType := typeOf.Field(index)
		if !fieldType.IsExported() {
			continue
		}
		tag := fieldType.Tag.Get("db")
		if tag == "-" {
			continue
		}
		name := tag
		if name == "" {
			name = fieldType.Name
		}
		result[strings.ToLower(name)] = value.Field(index)
	}
	return result
}
