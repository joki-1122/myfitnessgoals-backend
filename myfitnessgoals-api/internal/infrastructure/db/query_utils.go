package db

import (
	"time"

	"gorm.io/gorm"
)

type QueryBuilder struct {
	db *gorm.DB
}

func NewQueryBuilder(db *gorm.DB) *QueryBuilder {
	return &QueryBuilder{db: db}
}

func (qb *QueryBuilder) IsDeleted(isDeleted *bool, prefix string) *QueryBuilder {
	if isDeleted == nil {
		return qb
	}

	queryString := "deleted_at"
	if prefix != "" {
		queryString = prefix + ".deleted_at"
	}

	condition := " IS NULL"
	if *isDeleted {
		condition = " IS NOT NULL"
	}

	qb.db = qb.db.Where(queryString + condition)
	return qb
}

func (qb *QueryBuilder) UpdatedSince(date time.Time, prefix string) *QueryBuilder {
	queryString := "updated_at"
	if prefix != "" {
		queryString = prefix + ".updated_at"
	}

	qb.db = qb.db.Where(queryString+" > ?", date)
	return qb
}

func (qb *QueryBuilder) Paginate(page, pageSize int) *QueryBuilder {
	offset := (page - 1) * pageSize
	qb.db = qb.db.Offset(offset).Limit(pageSize)
	return qb
}

type PaginationResult struct {
	TotalItems int64
	Page       int
	PageSize   int
}

func (qb *QueryBuilder) GetPaginationInfo(model interface{}) (*PaginationResult, error) {
	var totalItems int64
	if err := qb.db.Model(model).Count(&totalItems).Error; err != nil {
		return nil, err
	}
	return &PaginationResult{TotalItems: totalItems}, nil
}
