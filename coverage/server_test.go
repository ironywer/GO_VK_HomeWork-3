package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func (srv *SearchClient) FindUsersWithOutValidation(limit, offset, query string) (*SearchResponse, error) {
	searcherParams := url.Values{}
	searcherParams.Add("limit", limit)
	searcherParams.Add("offset", offset)
	searcherParams.Add("query", query)

	searcherReq, err := http.NewRequest("GET", srv.URL+"?"+searcherParams.Encode(), nil)
	if err != nil {
		return nil, err
	}

	searcherReq.Header.Add("AccessToken", srv.AccessToken)
	resp, err := client.Do(searcherReq)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusBadRequest {
		var errResp SearchErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("invalid field: %s", errResp.Error)
	}

	var data []User
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	return &SearchResponse{Users: data}, nil
}
