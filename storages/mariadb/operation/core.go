package operation

import (
	"database/sql"
	"reflect"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var _columnMap map[string]string = make(map[string]string)

// Operation ...
type Operation struct {
	conn *gorm.DB
	db   *sql.DB
}

// Set ...
func (o *Operation) Set(conn *gorm.DB, db *sql.DB) {
	o.conn = conn
	o.db = db
	for _, table := range []interface{}{
		// TODO: define tables
	} {
		setColumnMap(table)
	}
}

func setColumnMap(table interface{}) (err error) {
	t := reflect.TypeOf(table)
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Name != "_" {
			_columnMap[t.Field(i).Name] = schema.NamingStrategy{}.ColumnName("", t.Field(i).Name)
		}
	}
	return nil
}

// GetTableName ...
func GetTableName(table interface{}) (tableName string) {
	names := strings.Split(reflect.TypeOf(table).String(), ".")
	name := names[len(names)-1]
	return schema.NamingStrategy{
		SingularTable: true,
	}.TableName(name)
}
