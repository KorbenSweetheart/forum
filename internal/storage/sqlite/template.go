package sqlite

import (
	"fmt"
	"strings"
	"text/template"
)

const (
	SELECT_QUERY = (`SELECT {{.Fields}}
					FROM {{.Table}}{{if .Joins}}
					{{.Joins}}{{end}}{{if .Where}}
					WHERE {{.Where}}{{end}}{{if .GroupBy}}
					GROUP BY {{.GroupBy}}{{end}}{{if .OrderBy}}
					ORDER BY {{.OrderBy}}{{end}}{{if .Limit}}
					LIMIT {{.Limit}}{{end}};`)

	INSERT_QUERY = (`INSERT INTO {{.Table}} ({{.Fields}})
					VALUES {{.Values}}{{if .Returning}} RETURNING {{.Returning}}{{end}};`)

	UPDATE_QUERY = (`UPDATE {{.Table}}
					SET {{.Set}}{{if .Where}}
					WHERE {{.Where}}{{end}}{{if .Returning}}
					RETURNING {{.Returning}}{{end}};`)

	DELETE_QUERY = (`DELETE FROM {{.Table}}{{if .Where}}
					WHERE {{.Where}}{{end}}{{if .Returning}}
					RETURNING {{.Returning}}{{end}};`)
)

var selectTemplate = template.Must(template.New("select").Parse(SELECT_QUERY))
var insertTemplate = template.Must(template.New("insert").Parse(INSERT_QUERY))
var updateTemplate = template.Must(template.New("update").Parse(UPDATE_QUERY))
var deleteTemplate = template.Must(template.New("delete").Parse(DELETE_QUERY))

func aliasColumns(table_alias string, columns []string, relation *string) []string {
	var aliased []string
	aliasPrefix := ""
	if relation != nil {
		aliasPrefix = *relation + "__"
	}

	for _, col := range columns {
		aliased = append(aliased, fmt.Sprintf(`"%s"."%s" as "%s%s"`, table_alias, col, aliasPrefix, col))
	}
	return aliased
}

type SelectContext struct {
	Fields  string
	Table   string
	Joins   string
	Where   string
	GroupBy string
	OrderBy string
	Limit   string
}

func (ctx *SelectContext) Render() (string, error) {
	var query strings.Builder
	err := selectTemplate.Execute(&query, ctx)
	if err != nil {
		return "", fmt.Errorf("failed to render select query: %w", err)
	}
	return query.String(), nil
}

type InsertContext struct {
	Table     string
	Fields    string
	Values    string
	Returning string
}

func (ctx *InsertContext) Render() (string, error) {
	var query strings.Builder
	err := insertTemplate.Execute(&query, ctx)
	if err != nil {
		return "", fmt.Errorf("failed to render insert query: %w", err)
	}
	return query.String(), nil
}

type UpdateContext struct {
	Table     string
	Set       string
	Where     string
	Returning string
}

func (ctx *UpdateContext) Render() (string, error) {
	var query strings.Builder
	err := updateTemplate.Execute(&query, ctx)
	if err != nil {
		return "", fmt.Errorf("failed to render update query: %w", err)
	}
	return query.String(), nil
}

type DeleteContext struct {
	Table     string
	Where     string
	Returning string
}

func (ctx *DeleteContext) Render() (string, error) {
	var query strings.Builder
	err := deleteTemplate.Execute(&query, ctx)
	if err != nil {
		return "", fmt.Errorf("failed to render delete query: %w", err)
	}
	return query.String(), nil
}
