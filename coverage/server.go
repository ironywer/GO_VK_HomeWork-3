package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
)

var (
	DefaultLimit = 100
	FilePath     = "dataset.xml"
)

type XMLUser struct {
	ID        int    `xml:"id"`
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	Age       int    `xml:"age"`
	About     string `xml:"about"`
	Gender    string `xml:"gender"`
}

type SortedUsers struct {
	users      []User
	orderField string
	orderBy    string
}

type UserXMLContainer struct {
	Users []XMLUser `xml:"row"`
}

func (s *SortedUsers) Len() int {
	return len(s.users)
}

func (s *SortedUsers) Less(i, j int) bool {
	if s.orderBy == "-1" {
		i, j = j, i
	}
	switch s.orderField {
	case "ID":
		return s.users[i].ID < s.users[j].ID
	case "Age":
		return s.users[i].Age < s.users[j].Age
	default:
		return s.users[i].Name < s.users[j].Name
	}
}

func (s *SortedUsers) Swap(i, j int) {
	s.users[i], s.users[j] = s.users[j], s.users[i]
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	errorResp := map[string]string{"Error": message}
	err := json.NewEncoder(w).Encode(errorResp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func parseParam(paramValue string, defaultValue int) (result int, err error) {
	if paramValue == "" {
		return defaultValue, nil
	}

	result, err = strconv.Atoi(paramValue)
	if err != nil {
		return -1, err
	}

	var ErrNegativeValue = errors.New("negative value is not allowed")

	if result < 0 {
		return -1, ErrNegativeValue
	}

	return result, nil
}

func filterUsers(allXMLUsers *UserXMLContainer, fn func(XMLUser) bool) []User {
	var users []User
	for _, user := range allXMLUsers.Users {
		if fn(user) {
			users = append(users, makeUserForResponse(user))
		}
	}
	return users
}

func makeUserForResponse(user XMLUser) User {
	return User{
		ID:     user.ID,
		Name:   user.FirstName + " " + user.LastName,
		Age:    user.Age,
		About:  strings.Split(user.About, "\n")[0],
		Gender: user.Gender,
	}
}

func isValidOrderField(orderField string) bool {
	return orderField == "" || orderField == "ID" || orderField == "Age" || orderField == "Name"
}

func isValidOrderBy(orderBy string) bool {
	return orderBy == "" || orderBy == "-1" || orderBy == "0" || orderBy == "1"
}

func SearchServer(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("AccessToken") == "" {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	queryParams := r.URL.Query()
	limit, err := parseParam(queryParams.Get("limit"), DefaultLimit)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid limit")
		return
	}
	offset, err := parseParam(queryParams.Get("offset"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid offset")
		return
	}
	if !isValidOrderField(queryParams.Get("order_field")) {
		writeError(w, http.StatusBadRequest, "OrderField invalid")
		return
	}
	orderField := queryParams.Get("order_field")

	if !isValidOrderBy(queryParams.Get("order_by")) {
		writeError(w, http.StatusBadRequest, "OrderBy invalid")
		return
	}
	orderBy := queryParams.Get("order_by")

	xmlData, err := os.ReadFile(FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	var allXMLUsers UserXMLContainer
	err = xml.Unmarshal(xmlData, &allXMLUsers)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	query := queryParams.Get("query")
	usersForResponse := SortedUsers{
		orderField: orderField,
		orderBy:    orderBy,
	}

	usersForResponse.users = filterUsers(&allXMLUsers, func(user XMLUser) bool {
		return strings.Contains(user.FirstName, query) || strings.Contains(user.LastName, query) || strings.Contains(user.About, query)
	})

	sort.Sort(&usersForResponse)
	startIndex := offset
	if startIndex > len(usersForResponse.users)-1 {
		startIndex = len(usersForResponse.users) - 1
	}
	endIndex := startIndex + limit
	if endIndex > len(usersForResponse.users) {
		endIndex = len(usersForResponse.users)
	}

	usersForResponse.users = usersForResponse.users[startIndex:endIndex]
	jsonResp, err := json.Marshal(usersForResponse.users)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(jsonResp); err != nil {
		writeError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
}
