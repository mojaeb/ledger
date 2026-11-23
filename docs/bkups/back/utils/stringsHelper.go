package utils

import (
	"fmt"
	"unicode/utf8"
)

func StringExists(a []string, x string) bool {
	for _, n := range a {
		if x == n {
			return true
		}
	}
	return false
}

func GetSchema(tenantId int64) string {
	return fmt.Sprintf("tenant_%d", tenantId)
}

func GetTableSchema(tenantId int64, tableName string) string {
	return fmt.Sprintf("tenant_%d.%s", tenantId, tableName)
}

func GetTableSchemaWithCotation(tenantId int64, tableName string) string {
	return fmt.Sprintf("\"tenant_%d\".\"%s\"", tenantId, tableName)
}

func GetSchemaPrefix(tenantId int64) string {
	return fmt.Sprintf("tenant_%d.", tenantId)
}

func RemoveInvalidUnicodeCharacters(s string) string {
	if !utf8.ValidString(s) {
		v := make([]rune, 0, len(s))
		for i, r := range s {
			if r == utf8.RuneError {
				_, size := utf8.DecodeRuneInString(s[i:])
				if size == 1 {
					continue
				}
			}
			v = append(v, r)
		}
		s = string(v)
	}
	return s
}
