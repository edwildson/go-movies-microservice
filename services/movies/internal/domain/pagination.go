package domain

// MoviePage is a paginated list of movies.
type MoviePage struct {
	Movies   []Movie
	Page     int32
	PageSize int32
	Total    int64
}

const (
	DefaultPage     int32 = 1
	DefaultPageSize int32 = 10
	MaxPageSize     int32 = 100
)

// NormalizePagination applies defaults and clamps page/page_size.
func NormalizePagination(page, pageSize int32) (int32, int32) {
	if page < 1 {
		page = DefaultPage
	}
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return page, pageSize
}
