package commons

import "math"

type Pagination struct {
	offset  uint
	PerPage uint `json:"perPage"`
	Page    uint `json:"page"`
	Pages   uint `json:"pages"`
	Total   uint `json:"total"`
}

func (p *Pagination) Paginate(totalTableRows uint, perPage uint, page uint) *Pagination {

	if perPage == 0 {
		perPage = PaginationDefaultPageSize
	}
	p.Total = totalTableRows
	//get upper bound page size
	p.Pages = uint(math.Ceil(float64(float64(totalTableRows) / float64(perPage))))
	p.Page = page

	//fetch size , This determines how many lines to fetch from database
	p.PerPage = perPage
	//fetch size offset default value
	p.offset = 0

	//it sets offset value per every page by given HTTP GET  page parameter
	if p.Page > 1 {
		p.offset = (p.Page * perPage) - perPage
	}

	return p

}

func (p *Pagination) GetOffset() uint {
	return p.offset
}
