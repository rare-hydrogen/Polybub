package Pagination

import (
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

type Pagination struct {
	Pages int
	Limit int
}

func checkPage(p int) int {
	// Offset for zero indexes
	if p < 1 {
		p = 1
	}
	return p
}

func checkLimit(l int) int {
	if l <= 0 {
		l = 10
	}
	return l
}

// Get Pagination obj from request URL parameters.
func GetPaginationFromRequest(req *http.Request) (Pagination, error) {
	var l int = 0
	var p int = 0

	if req.URL.Query().Has("page") {
		pageString := req.URL.Query().Get("page")
		pInt, err := strconv.ParseUint(pageString, 10, 64)
		if err != nil {
			return Pagination{}, err
		}
		p = checkPage(int(pInt))
	}

	if req.URL.Query().Has("limit") {
		limitString := req.URL.Query().Get("limit")
		lInt, err := strconv.ParseUint(limitString, 10, 64)
		if err != nil {
			return Pagination{}, err
		}
		l = checkLimit(int(lInt))
	}

	return Pagination{
		Pages: p,
		Limit: l,
	}, nil
}

// Applies offsets and limits to db transactions. Should be used by Services.
func Paginate(pagination Pagination, db *gorm.DB) *gorm.DB {
	var p = checkPage(pagination.Pages)
	var l = checkLimit(pagination.Limit)

	// Offset for zero indexes
	return db.Offset((p - 1) * l).Limit(l)
}

// After a transaction is run, run it again but get the total count
func GetTotalCount(db *gorm.DB) int32 {
	var count int64

	// Wipe the offset and limit entirely
	db.Offset(-1).
		Limit(-1).
		Count(&count)

	return int32(count)
}
