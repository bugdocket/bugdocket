package store

import (
	"encoding/binary"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestInt8ScansIntoDecimalString(t *testing.T) {
	t.Parallel()
	m := pgtype.NewMap()
	registerIDCodec(m)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, 42)

	var s string
	plan := m.PlanScan(pgtype.Int8OID, pgtype.BinaryFormatCode, &s)
	if err := plan.Scan(buf, &s); err != nil {
		t.Fatal(err)
	}
	if s != "42" {
		t.Fatalf("binary string: %q", s)
	}

	var n int64
	plan = m.PlanScan(pgtype.Int8OID, pgtype.BinaryFormatCode, &n)
	if err := plan.Scan(buf, &n); err != nil || n != 42 {
		t.Fatalf("int64 still scans: %v %d", err, n)
	}

	var p *string
	plan = m.PlanScan(pgtype.Int8OID, pgtype.BinaryFormatCode, &p)
	if err := plan.Scan(nil, &p); err != nil || p != nil {
		t.Fatalf("null pointer: %v %v", err, p)
	}
	if err := plan.Scan(buf, &p); err != nil || p == nil || *p != "42" {
		t.Fatalf("pointer string: %v %v", err, p)
	}

	plan = m.PlanScan(pgtype.Int8OID, pgtype.TextFormatCode, &s)
	if err := plan.Scan([]byte("7"), &s); err != nil || s != "7" {
		t.Fatalf("text string: %v %q", err, s)
	}
}
