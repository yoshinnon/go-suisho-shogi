package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// RawQuery は任意のSELECT文を実行し、カラム名をキーとするmapのスライスを返す
// ※ rankings など動的クエリ用の汎用メソッド
func (d *DB) RawQuery(ctx context.Context, sql string, args ...any) ([]map[string]any, error) {
	rows, err := d.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("RawQuery: %w", err)
	}
	defer rows.Close()

	fields := rows.FieldDescriptions()
	var result []map[string]any

	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		row := make(map[string]any, len(fields))
		for i, f := range fields {
			row[string(f.Name)] = vals[i]
		}
		result = append(result, row)
	}
	_ = pgx.Rows(nil) // pgx インポート確認用
	return result, nil
}
