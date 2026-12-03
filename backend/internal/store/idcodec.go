package store

import (
	"encoding/binary"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
)

// int8StringCodec scans Postgres int8 into a Go string as a decimal, and
// leaves every other destination (int, int64, counts) on the default codec.
// Row ids are bigint in the database and decimal strings in the API.
type int8StringCodec struct {
	pgtype.Int8Codec
}

func (c int8StringCodec) PlanScan(m *pgtype.Map, oid uint32, format int16, target any) pgtype.ScanPlan {
	if _, ok := target.(*string); ok {
		switch format {
		case pgtype.BinaryFormatCode:
			return scanPlanBinaryInt8ToString{}
		case pgtype.TextFormatCode:
			return scanPlanTextInt8ToString{}
		}
	}
	return c.Int8Codec.PlanScan(m, oid, format, target)
}

func registerIDCodec(m *pgtype.Map) {
	m.RegisterType(&pgtype.Type{
		Name:  "int8",
		OID:   pgtype.Int8OID,
		Codec: int8StringCodec{},
	})
}

type scanPlanBinaryInt8ToString struct{}

func (scanPlanBinaryInt8ToString) Scan(src []byte, dst any) error {
	s, ok := dst.(*string)
	if !ok {
		return pgtype.ErrScanTargetTypeChanged
	}
	if src == nil {
		return fmt.Errorf("cannot scan NULL into *string")
	}
	if len(src) != 8 {
		return fmt.Errorf("int8: got %d bytes, want 8", len(src))
	}
	*s = strconv.FormatInt(int64(binary.BigEndian.Uint64(src)), 10)
	return nil
}

type scanPlanTextInt8ToString struct{}

func (scanPlanTextInt8ToString) Scan(src []byte, dst any) error {
	s, ok := dst.(*string)
	if !ok {
		return pgtype.ErrScanTargetTypeChanged
	}
	if src == nil {
		return fmt.Errorf("cannot scan NULL into *string")
	}
	*s = string(src)
	return nil
}
