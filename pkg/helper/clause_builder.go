package helper

import "gorm.io/gorm/clause"

type ClauseBuilder struct {
	clauses []clause.Expression
}

func NewClauseBuilder() *ClauseBuilder {
	return &ClauseBuilder{}
}

func (b *ClauseBuilder) Clone() *ClauseBuilder {
	newClauses := make([]clause.Expression, len(b.clauses))
	copy(newClauses, b.clauses)
	return &ClauseBuilder{clauses: newClauses}
}

func (b *ClauseBuilder) WithPagination(limit, page int) *ClauseBuilder {
	offset := (page - 1) * limit
	if limit > 0 {
		b.clauses = append(b.clauses, clause.Limit{Limit: &limit, Offset: offset})
	}
	return b
}

func (b *ClauseBuilder) WithSearch(search string, columns ...string) *ClauseBuilder {
	if search == "" || len(columns) == 0 {
		return b
	}

	var exprs []clause.Expression
	for _, col := range columns {
		exprs = append(exprs, clause.Like{
			Column: clause.Column{Name: col},
			Value:  "%" + search + "%",
		})
	}

	b.clauses = append(b.clauses, clause.Where{
		Exprs: []clause.Expression{
			clause.Or(exprs...),
		},
	})

	return b
}

func (b *ClauseBuilder) WithDateRange(from, to string) *ClauseBuilder {
	if from != "" && to != "" {
		b.clauses = append(b.clauses, clause.Where{
			Exprs: []clause.Expression{
				clause.Gte{Column: clause.Column{Name: "created_at"}, Value: from},
				clause.Lte{Column: clause.Column{Name: "created_at"}, Value: to},
			},
		})
	}
	return b
}

func (b *ClauseBuilder) WithSort(sortBy, sortOrder string) *ClauseBuilder {
	sortColumn := "created_at"
	if sortBy != "" {
		sortColumn = sortBy
	}
	desc := sortOrder == "desc"
	b.clauses = append(b.clauses, clause.OrderBy{
		Columns: []clause.OrderByColumn{{Column: clause.Column{Name: sortColumn}, Desc: desc}},
	})
	return b
}

func (b *ClauseBuilder) Build() []clause.Expression {
	return b.clauses
}
