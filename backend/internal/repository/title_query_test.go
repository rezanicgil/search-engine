package repository

import (
	"reflect"
	"strings"
	"testing"
)

func TestTitleConditions(t *testing.T) {
	const (
		index = "MATCH(title) AGAINST(? IN BOOLEAN MODE)"
		like  = "title LIKE ?"
	)
	for query, want := range map[string]struct {
		conditions string
		args       []interface{}
	}{
		"orchard":           {index, []interface{}{"+orchard*"}},
		"  orchard  guide ": {index, []interface{}{"+orchard* +guide*"}},
		`"orchard guide"`:   {index, []interface{}{"+orchard* +guide*"}},
		"go recipes":        {like + " AND " + index, []interface{}{"%go%", "+recipes*"}},
		"The Orchard":       {like + " AND " + index, []interface{}{"%The%", "+Orchard*"}},
		"C++":               {like, []interface{}{"%C++%"}},
		"event-driven":      {like, []interface{}{"%event-driven%"}},
		// Two letters, four bytes: too short for the index.
		"çö":   {like, []interface{}{"%çö%"}},
		"çöl":  {index, []interface{}{"+çöl*"}},
		"100%": {like, []interface{}{`%100\%%`}},
		`a_b\`: {like, []interface{}{`%a\_b\\%`}},
		"***":  {like, []interface{}{"%***%"}},
		"   ":  {"", nil},
	} {
		conditions, args := titleConditions(query, 3)
		if got := strings.Join(conditions, " AND "); got != want.conditions {
			t.Errorf("%q: conditions = %q, want %q", query, got, want.conditions)
		}
		if !reflect.DeepEqual(args, want.args) {
			t.Errorf("%q: args = %q, want %q", query, args, want.args)
		}
	}
}
