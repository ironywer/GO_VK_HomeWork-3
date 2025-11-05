package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

type TestCase struct {
	Request  SearchRequest
	Response *SearchResponse
	HasError bool
	ErrorStr string
}

type TestcasesForBadLimitAndOffset struct {
	Limit    string
	Offset   string
	Query    string
	Response *SearchResponse
	HasError bool
	ErrorStr string
}

func SlowServer(_ http.ResponseWriter, _ *http.Request) {
	time.Sleep(2 * time.Second)
}

func assertErrorMatches(t *testing.T, caseNum int, got, expected string) {
	if got != expected {
		t.Errorf("[%d] wrong error: expected %s, got %s", caseNum, expected, got)
	}
}

func assertResponseMatches(t *testing.T, caseNum int, got, expected *SearchResponse) {
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("[%d] wrong data: expected %#v, got %#v", caseNum, expected, got)
	}
}

func BadJSONServer(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusBadRequest)
	w.Write([]byte(`{"asdasd"`)) // nolint:errcheck
}

func BadJSONResponseServer(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"id":1`)) // nolint:errcheck
}

func TestResponseUnmarshal(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(BadJSONResponseServer))
	searcherClient := &SearchClient{
		URL:         testServer.URL,
		AccessToken: "12345",
	}

	testCase := TestCase{
		Request: SearchRequest{
			Limit:      1,
			Offset:     0,
			Query:      "on",
			OrderField: "Name",
			OrderBy:    1,
		},
		Response: nil,
		HasError: true,
		ErrorStr: "cant unpack result json: unexpected end of JSON input",
	}

	_, err := searcherClient.FindUsers(testCase.Request)
	if err == nil {
		t.Errorf("expected error, got nil")
	} else if err.Error() != testCase.ErrorStr {
		t.Errorf("wrong error: expected %s, got %s", testCase.ErrorStr, err.Error())
	}
	testServer.Close()

}

func TestErrorUnmarshal(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(BadJSONServer))
	searcherClient := &SearchClient{
		URL:         testServer.URL,
		AccessToken: "12345",
	}

	testCase := TestCase{
		Request: SearchRequest{
			Limit:      1,
			Offset:     1,
			Query:      "on",
			OrderField: "asdasd",
			OrderBy:    1,
		},
		Response: nil,
		HasError: true,
		ErrorStr: "cant unpack error json: unexpected end of JSON input",
	}

	_, err := searcherClient.FindUsers(testCase.Request)
	if err == nil {
		t.Errorf("expected error, got nil")
	} else if err.Error() != testCase.ErrorStr {
		t.Errorf("wrong error: expected %s, got %s", testCase.ErrorStr, err.Error())
	}
	testServer.Close()

}

func TestUnknownError(t *testing.T) {
	searcherClient := &SearchClient{
		URL:         "",
		AccessToken: "passwd",
	}

	testCase := TestCase{
		Request: SearchRequest{
			Limit:      1,
			Offset:     0,
			Query:      "",
			OrderField: "",
			OrderBy:    1,
		},
		Response: nil,
		HasError: true,
		ErrorStr: "unknown error Get \"?limit=2&offset=0&order_by=1&order_field=&query=\": unsupported protocol scheme \"\"",
	}

	_, err := searcherClient.FindUsers(testCase.Request)
	if err == nil {
		t.Errorf("expected error, got nil")
	} else if err.Error() != testCase.ErrorStr {
		t.Errorf("wrong error: expected %s, got %s", testCase.ErrorStr, err.Error())
	}
}

func TestNoAccessToken(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(SearchServer))
	searcherClient := &SearchClient{
		URL: testServer.URL,
	}

	testCase := TestCase{
		Request: SearchRequest{
			Limit:      1,
			Offset:     1,
			Query:      "on",
			OrderField: "Name",
			OrderBy:    1,
		},
		Response: nil,
		HasError: true,
		ErrorStr: "bad AccessToken",
	}

	_, err := searcherClient.FindUsers(testCase.Request)
	if err == nil {
		t.Errorf("expected error, got nil")
	} else if err.Error() != testCase.ErrorStr {
		t.Errorf("wrong error: expected %s, got %s", testCase.ErrorStr, err.Error())
	}
	testServer.Close()
}

func TestClientTimeOut(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(SlowServer))
	searcherClient := &SearchClient{
		URL:         testServer.URL,
		AccessToken: "12345",
	}

	testCase := TestCase{
		Request: SearchRequest{
			Limit:      1,
			Offset:     0,
			Query:      "",
			OrderField: "",
			OrderBy:    1,
		},
		Response: nil,
		HasError: true,
		ErrorStr: "timeout for limit=2&offset=0&order_by=1&order_field=&query=",
	}

	_, err := searcherClient.FindUsers(testCase.Request)
	if err == nil {
		t.Errorf("expected error, got nil")
	} else if err.Error() != testCase.ErrorStr {
		t.Errorf("wrong error: expected %s, got %s", testCase.ErrorStr, err.Error())
	}
	testServer.Close()
}

func TestLimitAndOffset(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(SearchServer))
	searcherClient := &SearchClient{
		URL:         testServer.URL,
		AccessToken: "12345",
	}

	testcases := []TestcasesForBadLimitAndOffset{
		{
			Limit:    "q",
			Offset:   "1",
			Response: nil,
			HasError: true,
			ErrorStr: "invalid field: invalid limit",
		},
		{
			Limit:    "2",
			Offset:   "q",
			Response: nil,
			HasError: true,
			ErrorStr: "invalid field: invalid offset",
		},
		{
			Limit:    "2",
			Offset:   "-2",
			Response: nil,
			HasError: true,
			ErrorStr: "invalid field: invalid offset",
		},
		{
			Limit:  "",
			Offset: "",
			Query:  "Terrell",
			Response: &SearchResponse{
				Users: []User{
					{
						ID:     18,
						Name:   "Terrell Hall",
						Age:    27,
						About:  "Ut nostrud est est elit incididunt consequat sunt ut aliqua sunt sunt. Quis consectetur amet occaecat nostrud duis. Fugiat in irure consequat laborum ipsum tempor non deserunt laboris id ullamco cupidatat sit. Officia cupidatat aliqua veniam et ipsum labore eu do aliquip elit cillum. Labore culpa exercitation sint sint.",
						Gender: "male",
					},
				},
				NextPage: false,
			},
			HasError: false,
			ErrorStr: "",
		},
	}

	for caseNum, item := range testcases {
		resp, err := searcherClient.FindUsersWithOutValidation(item.Limit, item.Offset, item.Query)
		if err != nil {
			if !item.HasError {
				t.Errorf("[%d] unexpected error %s", caseNum, err.Error())
			} else {
				assertErrorMatches(t, caseNum, err.Error(), item.ErrorStr)
			}
		} else if item.HasError {
			t.Errorf("[%d] expected error, got nil", caseNum)
		}
		assertResponseMatches(t, caseNum, resp, item.Response)
	}
	testServer.Close()

}

func TestInternalServerError(t *testing.T) {
	FilePath = "asd.xml"
	defer func() {
		FilePath = "dataset.xml"
	}()
	testServer := httptest.NewServer(http.HandlerFunc(SearchServer))
	searcherClient := &SearchClient{
		URL:         testServer.URL,
		AccessToken: "12345",
	}

	testCase := TestCase{
		Request: SearchRequest{
			Limit:      1,
			Offset:     1,
			Query:      "on",
			OrderField: "Name",
			OrderBy:    1,
		},
		Response: nil,
		HasError: true,
		ErrorStr: "SearchServer fatal error",
	}

	_, err := searcherClient.FindUsers(testCase.Request)
	if err == nil {
		t.Errorf("expected error, got nil")
	} else if err.Error() != testCase.ErrorStr {
		t.Errorf("wrong error: expected %s, got %s", testCase.ErrorStr, err.Error())
	}
	testServer.Close()

}

func TestSearchServer(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(SearchServer))
	searcherClient := &SearchClient{
		URL:         testServer.URL,
		AccessToken: "12345",
	}
	testcases := []TestCase{
		{
			Request: SearchRequest{
				Limit:      26,
				Offset:     0,
				Query:      "",
				OrderField: "ID",
				OrderBy:    1,
			},
			Response: &SearchResponse{
				Users: []User{
					{
						ID:     0,
						Name:   "Boyd Wolf",
						Age:    22,
						About:  "Nulla cillum enim voluptate consequat laborum esse excepteur occaecat commodo nostrud excepteur ut cupidatat. Occaecat minim incididunt ut proident ad sint nostrud ad laborum sint pariatur. Ut nulla commodo dolore officia. Consequat anim eiusmod amet commodo eiusmod deserunt culpa. Ea sit dolore nostrud cillum proident nisi mollit est Lorem pariatur. Lorem aute officia deserunt dolor nisi aliqua consequat nulla nostrud ipsum irure id deserunt dolore. Minim reprehenderit nulla exercitation labore ipsum.",
						Gender: "male",
					},
					{
						ID:     1,
						Name:   "Hilda Mayer",
						Age:    21,
						About:  "Sit commodo consectetur minim amet ex. Elit aute mollit fugiat labore sint ipsum dolor cupidatat qui reprehenderit. Eu nisi in exercitation culpa sint aliqua nulla nulla proident eu. Nisi reprehenderit anim cupidatat dolor incididunt laboris mollit magna commodo ex. Cupidatat sit id aliqua amet nisi et voluptate voluptate commodo ex eiusmod et nulla velit.",
						Gender: "female",
					},
					{
						ID:     2,
						Name:   "Brooks Aguilar",
						Age:    25,
						About:  "Velit ullamco est aliqua voluptate nisi do. Voluptate magna anim qui cillum aliqua sint veniam reprehenderit consectetur enim. Laborum dolore ut eiusmod ipsum ad anim est do tempor culpa ad do tempor. Nulla id aliqua dolore dolore adipisicing.",
						Gender: "male",
					},
					{
						ID:     3,
						Name:   "Everett Dillard",
						Age:    27,
						About:  "Sint eu id sint irure officia amet cillum. Amet consectetur enim mollit culpa laborum ipsum adipisicing est laboris. Adipisicing fugiat esse dolore aliquip quis laborum aliquip dolore. Pariatur do elit eu nostrud occaecat.",
						Gender: "male",
					},
					{
						ID:     4,
						Name:   "Owen Lynn",
						Age:    30,
						About:  "Elit anim elit eu et deserunt veniam laborum commodo irure nisi ut labore reprehenderit fugiat. Ipsum adipisicing labore ullamco occaecat ut. Ea deserunt ad dolor eiusmod aute non enim adipisicing sit ullamco est ullamco. Elit in proident pariatur elit ullamco quis. Exercitation amet nisi fugiat voluptate esse sit et consequat sit pariatur labore et.",
						Gender: "male",
					},
					{
						ID:     5,
						Name:   "Beulah Stark",
						Age:    30,
						About:  "Enim cillum eu cillum velit labore. In sint esse nulla occaecat voluptate pariatur aliqua aliqua non officia nulla aliqua. Fugiat nostrud irure officia minim cupidatat laborum ad incididunt dolore. Fugiat nostrud eiusmod ex ea nulla commodo. Reprehenderit sint qui anim non ad id adipisicing qui officia Lorem.",
						Gender: "female",
					},
					{
						ID:     6,
						Name:   "Jennings Mays",
						Age:    39,
						About:  "Veniam consectetur non non aliquip exercitation quis qui. Aliquip duis ut ad commodo consequat ipsum cupidatat id anim voluptate deserunt enim laboris. Sunt nostrud voluptate do est tempor esse anim pariatur. Ea do amet Lorem in mollit ipsum irure Lorem exercitation. Exercitation deserunt adipisicing nulla aute ex amet sint tempor incididunt magna. Quis et consectetur dolor nulla reprehenderit culpa laboris voluptate ut mollit. Qui ipsum nisi ullamco sit exercitation nisi magna fugiat anim consectetur officia.",
						Gender: "male",
					},
					{
						ID:     7,
						Name:   "Leann Travis",
						Age:    34,
						About:  "Lorem magna dolore et velit ut officia. Cupidatat deserunt elit mollit amet nulla voluptate sit. Quis aute aliquip officia deserunt sint sint nisi. Laboris sit et ea dolore consequat laboris non. Consequat do enim excepteur qui mollit consectetur eiusmod laborum ut duis mollit dolor est. Excepteur amet duis enim laborum aliqua nulla ea minim.",
						Gender: "female",
					},
					{
						ID:     8,
						Name:   "Glenn Jordan",
						Age:    29,
						About:  "Duis reprehenderit sit velit exercitation non aliqua magna quis ad excepteur anim. Eu cillum cupidatat sit magna cillum irure occaecat sunt officia officia deserunt irure. Cupidatat dolor cupidatat ipsum minim consequat Lorem adipisicing. Labore fugiat cupidatat nostrud voluptate ea eu pariatur non. Ipsum quis occaecat irure amet esse eu fugiat deserunt incididunt Lorem esse duis occaecat mollit.",
						Gender: "male",
					},
					{
						ID:     9,
						Name:   "Rose Carney",
						Age:    36,
						About:  "Voluptate ipsum ad consequat elit ipsum tempor irure consectetur amet. Et veniam sunt in sunt ipsum non elit ullamco est est eu. Exercitation ipsum do deserunt do eu adipisicing id deserunt duis nulla ullamco eu. Ad duis voluptate amet quis commodo nostrud occaecat minim occaecat commodo. Irure sint incididunt est cupidatat laborum in duis enim nulla duis ut in ut. Cupidatat ex incididunt do ullamco do laboris eiusmod quis nostrud excepteur quis ea.",
						Gender: "female",
					},
					{
						ID:     10,
						Name:   "Henderson Maxwell",
						Age:    30,
						About:  "Ex et excepteur anim in eiusmod. Cupidatat sunt aliquip exercitation velit minim aliqua ad ipsum cillum dolor do sit dolore cillum. Exercitation eu in ex qui voluptate fugiat amet.",
						Gender: "male",
					},
					{
						ID:     11,
						Name:   "Gilmore Guerra",
						Age:    32,
						About:  "Labore consectetur do sit et mollit non incididunt. Amet aute voluptate enim et sit Lorem elit. Fugiat proident ullamco ullamco sint pariatur deserunt eu nulla consectetur culpa eiusmod. Veniam irure et deserunt consectetur incididunt ad ipsum sint. Consectetur voluptate adipisicing aute fugiat aliquip culpa qui nisi ut ex esse ex. Sint et anim aliqua pariatur.",
						Gender: "male",
					},
					{
						ID:     12,
						Name:   "Cruz Guerrero",
						Age:    36,
						About:  "Sunt enim ad fugiat minim id esse proident laborum magna magna. Velit anim aliqua nulla laborum consequat veniam reprehenderit enim fugiat ipsum mollit nisi. Nisi do reprehenderit aute sint sit culpa id Lorem proident id tempor. Irure ut ipsum sit non quis aliqua in voluptate magna. Ipsum non aliquip quis incididunt incididunt aute sint. Minim dolor in mollit aute duis consectetur.",
						Gender: "male",
					},
					{
						ID:     13,
						Name:   "Whitley Davidson",
						Age:    40,
						About:  "Consectetur dolore anim veniam aliqua deserunt officia eu. Et ullamco commodo ad officia duis ex incididunt proident consequat nostrud proident quis tempor. Sunt magna ad excepteur eu sint aliqua eiusmod deserunt proident. Do labore est dolore voluptate ullamco est dolore excepteur magna duis quis. Quis laborum deserunt ipsum velit occaecat est laborum enim aute. Officia dolore sit voluptate quis mollit veniam. Laborum nisi ullamco nisi sit nulla cillum et id nisi.",
						Gender: "male",
					},
					{
						ID:     14,
						Name:   "Nicholson Newman",
						Age:    23,
						About:  "Tempor minim reprehenderit dolore et ad. Irure id fugiat incididunt do amet veniam ex consequat. Quis ad ipsum excepteur eiusmod mollit nulla amet velit quis duis ut irure.",
						Gender: "male",
					},
					{
						ID:     15,
						Name:   "Allison Valdez",
						Age:    21,
						About:  "Labore excepteur voluptate velit occaecat est nisi minim. Laborum ea et irure nostrud enim sit incididunt reprehenderit id est nostrud eu. Ullamco sint nisi voluptate cillum nostrud aliquip et minim. Enim duis esse do aute qui officia ipsum ut occaecat deserunt. Pariatur pariatur nisi do ad dolore reprehenderit et et enim esse dolor qui. Excepteur ullamco adipisicing qui adipisicing tempor minim aliquip.",
						Gender: "male",
					},
					{
						ID:     16,
						Name:   "Annie Osborn",
						Age:    35,
						About:  "Consequat fugiat veniam commodo nisi nostrud culpa pariatur. Aliquip velit adipisicing dolor et nostrud. Eu nostrud officia velit eiusmod ullamco duis eiusmod ad non do quis.",
						Gender: "female",
					},
					{
						ID:     17,
						Name:   "Dillard Mccoy",
						Age:    36,
						About:  "Laborum voluptate sit ipsum tempor dolore. Adipisicing reprehenderit minim aliqua est. Consectetur enim deserunt incididunt elit non consectetur nisi esse ut dolore officia do ipsum.",
						Gender: "male",
					},
					{
						ID:     18,
						Name:   "Terrell Hall",
						Age:    27,
						About:  "Ut nostrud est est elit incididunt consequat sunt ut aliqua sunt sunt. Quis consectetur amet occaecat nostrud duis. Fugiat in irure consequat laborum ipsum tempor non deserunt laboris id ullamco cupidatat sit. Officia cupidatat aliqua veniam et ipsum labore eu do aliquip elit cillum. Labore culpa exercitation sint sint.",
						Gender: "male",
					},
					{
						ID:     19,
						Name:   "Bell Bauer",
						Age:    26,
						About:  "Nulla voluptate nostrud nostrud do ut tempor et quis non aliqua cillum in duis. Sit ipsum sit ut non proident exercitation. Quis consequat laboris deserunt adipisicing eiusmod non cillum magna.",
						Gender: "male",
					},
					{
						ID:     20,
						Name:   "Lowery York",
						Age:    27,
						About:  "Dolor enim sit id dolore enim sint nostrud deserunt. Occaecat minim enim veniam proident mollit Lorem irure ex. Adipisicing pariatur adipisicing aliqua amet proident velit. Magna commodo culpa sit id.",
						Gender: "male",
					},
					{
						ID:     21,
						Name:   "Johns Whitney",
						Age:    26,
						About:  "Elit sunt exercitation incididunt est ea quis do ad magna. Commodo laboris nisi aliqua eu incididunt eu irure. Labore ullamco quis deserunt non cupidatat sint aute in incididunt deserunt elit velit. Duis est mollit veniam aliquip. Nulla sunt veniam anim et sint dolore.",
						Gender: "male",
					},
					{
						ID:     22,
						Name:   "Beth Wynn",
						Age:    31,
						About:  "Proident non nisi dolore id non. Aliquip ex anim cupidatat dolore amet veniam tempor non adipisicing. Aliqua adipisicing eu esse quis reprehenderit est irure cillum duis dolor ex. Laborum do aute commodo amet. Fugiat aute in excepteur ut aliqua sint fugiat do nostrud voluptate duis do deserunt. Elit esse ipsum duis ipsum.",
						Gender: "female",
					},
					{
						ID:     23,
						Name:   "Gates Spencer",
						Age:    21,
						About:  "Dolore magna magna commodo irure. Proident culpa nisi veniam excepteur sunt qui et laborum tempor. Qui proident Lorem commodo dolore ipsum.",
						Gender: "male",
					},
					{
						ID:     24,
						Name:   "Gonzalez Anderson",
						Age:    33,
						About:  "Quis consequat incididunt in ex deserunt minim aliqua ea duis. Culpa nisi excepteur sint est fugiat cupidatat nulla magna do id dolore laboris. Aute cillum eiusmod do amet dolore labore commodo do pariatur sit id. Do irure eiusmod reprehenderit non in duis sunt ex. Labore commodo labore pariatur ex minim qui sit elit.",
						Gender: "male",
					},
				},
				NextPage: true,
			},
			HasError: false,
			ErrorStr: "",
		},
		{
			Request: SearchRequest{
				Limit:      0,
				Offset:     1,
				Query:      "Terrell",
				OrderField: "",
				OrderBy:    0,
			},
			Response: &SearchResponse{
				Users:    []User{},
				NextPage: true,
			},
			HasError: false,
			ErrorStr: "",
		},
		{
			Request: SearchRequest{
				Limit:      1,
				Offset:     1,
				Query:      "on",
				OrderField: "orderFieldError",
				OrderBy:    1,
			},
			Response: nil,
			HasError: true,
			ErrorStr: "OrderField" + " orderFieldError " + "invalid",
		},
		{
			Request: SearchRequest{
				Limit:      -1,
				Offset:     1,
				Query:      "on",
				OrderField: "Name",
				OrderBy:    1,
			},
			Response: nil,
			HasError: true,
			ErrorStr: "limit must be > 0",
		},
		{
			Request: SearchRequest{
				Limit:      1,
				Offset:     -1,
				Query:      "on",
				OrderField: "Age",
				OrderBy:    1,
			},
			Response: nil,
			HasError: true,
			ErrorStr: "offset must be > 0",
		},
		{
			Request: SearchRequest{
				Limit:      1,
				Offset:     1,
				Query:      "on",
				OrderField: "Name",
				OrderBy:    4,
			},
			Response: nil,
			HasError: true,
			ErrorStr: "unknown bad request error: OrderBy invalid",
		},
		{
			Request: SearchRequest{
				Limit:      0,
				Offset:     2,
				Query:      "",
				OrderField: "Age",
				OrderBy:    -1,
			},
			Response: &SearchResponse{
				Users:    []User{},
				NextPage: true,
			},
			HasError: false,
			ErrorStr: "",
		},
		{
			Request: SearchRequest{
				Limit:      4,
				Offset:     0,
				Query:      "Johns",
				OrderField: "",
				OrderBy:    1,
			},
			Response: &SearchResponse{
				Users: []User{
					{
						ID:     21,
						Name:   "Johns Whitney",
						Age:    26,
						About:  "Elit sunt exercitation incididunt est ea quis do ad magna. Commodo laboris nisi aliqua eu incididunt eu irure. Labore ullamco quis deserunt non cupidatat sint aute in incididunt deserunt elit velit. Duis est mollit veniam aliquip. Nulla sunt veniam anim et sint dolore.",
						Gender: "male",
					},
				},
				NextPage: false,
			},
			HasError: false,
			ErrorStr: "",
		},
		{
			Request: SearchRequest{
				Limit:      2,
				Offset:     3,
				Query:      "A",
				OrderField: "Name",
				OrderBy:    -1,
			},
			Response: &SearchResponse{
				Users: []User{
					{
						ID:     27,
						Name:   "Rebekah Sutton",
						Age:    26,
						About:  "Aliqua exercitation ad nostrud et exercitation amet quis cupidatat esse nostrud proident. Ullamco voluptate ex minim consectetur ea cupidatat in mollit reprehenderit voluptate labore sint laboris. Minim cillum et incididunt pariatur amet do esse. Amet irure elit deserunt quis culpa ut deserunt minim proident cupidatat nisi consequat ipsum.",
						Gender: "female",
					},
					{
						ID:     20,
						Name:   "Lowery York",
						Age:    27,
						About:  "Dolor enim sit id dolore enim sint nostrud deserunt. Occaecat minim enim veniam proident mollit Lorem irure ex. Adipisicing pariatur adipisicing aliqua amet proident velit. Magna commodo culpa sit id.",
						Gender: "male",
					},
				},
				NextPage: true,
			},
			HasError: false,
			ErrorStr: "",
		},
	}

	for caseNum, item := range testcases {
		resp, err := searcherClient.FindUsers(item.Request)
		if err != nil {
			if !item.HasError {
				t.Errorf("[%d] unexpected error %s", caseNum, err.Error())
			} else if err.Error() != item.ErrorStr {
				t.Errorf("[%d] wrong error: expected %s, got %s", caseNum, item.ErrorStr, err.Error())

			}

		}
		if err == nil && item.HasError {
			t.Errorf("[%d] expected error, got nil", caseNum)
		}

		if !reflect.DeepEqual(resp, item.Response) {
			t.Errorf("[%d] wrong data: expected %#v, got %#v", caseNum, item.Response, resp)
		}

	}
	testServer.Close()
}
