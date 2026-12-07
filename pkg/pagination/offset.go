package pagination

import (
	"net/http"
	"strconv"
)

type OffsetPageParams struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func OffsetPageParamsParse(r *http.Request) (*OffsetPageParams, error) {
	query := r.URL.Query()
	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil {
		return nil, err
	}
	offset, err := strconv.Atoi(query.Get("offset"))
	if err != nil {
		return nil, err
	}

	return &OffsetPageParams{
		Limit:  limit,
		Offset: offset,
	}, nil
}
