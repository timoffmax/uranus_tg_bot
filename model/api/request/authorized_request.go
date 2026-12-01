package request

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/go-querystring/query"
	"github.com/timoffmax/vocabulary-bot/config"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const API_URL = "https://api.telegram.org/bot{{token}}/{{method_name}}"

const ContentTypeFormUrlEncoded = "application/x-www-form-urlencoded"
const ContentTypeJson = "application/json; charset=UTF-8"
const ContentTypeFormData = "multipart/form-data"

const RequestMethodGET = "GET"
const RequestMethodPOST = "POST"

const HeaderContentType = "Content-Type"

// HttpClientTimeout bounds one API call; it must exceed the getUpdates long-poll timeout.
const HttpClientTimeout = 60 * time.Second

type AuthorizedRequest struct {
	Token              string      `json:"token"`
	ApiMethod          string      `json:"api_method"`
	RequestMethod      string      `json:"request_method"`
	RequestContentType string      `json:"request_content_type"`
	Payload            interface{} `json:"payload"`
}

type ResponseInfo struct {
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message"`
	Payload    interface{} `json:"payload"`
}

type AbstractTgPayload struct {
	Ok          bool        `json:"ok"`
	Description string      `json:"description"`
	Result      interface{} `json:"result"`
}

func (r *AuthorizedRequest) Send(respPayload interface{}) (ResponseInfo, error) {
	var result ResponseInfo
	var response *http.Response
	request, err := prepareRequest(r)

	if nil == err {
		response, err = sendRequest(request)
	}

	// TODO: Use a logger
	if nil != err {
		err = hideRequestURL(r, err)
		fmt.Println("Request error: ", err)
	}

	if (nil == err) && (nil != response) {
		defer response.Body.Close()

		result = parseResponse(response, &respPayload)

		if http.StatusOK != result.StatusCode {
			fmt.Println("Response error: ", result.StatusCode, " - ", result.Message)
		}
	}

	return result, err
}

/*
*
Creates the request and prepares its body and parameters
*/
func prepareRequest(r *AuthorizedRequest) (*http.Request, error) {
	authorizeRequest(r)

	requestURL := prepareRequestURL(r)
	jsonPayload, _ := json.Marshal(r.Payload)

	request, err := http.NewRequest(r.RequestMethod, requestURL, bytes.NewBuffer(jsonPayload))

	if nil == err {
		request.Header.Set(HeaderContentType, r.RequestContentType)
	}

	return request, err

}

/*
*
Sets auth parameters
*/
func authorizeRequest(r *AuthorizedRequest) {
	r.Token = config.GetTgBotToken()

	if "" == r.Token {
		panic("Can't make a request: Telegram bot token is not set")
	}
}

/*
*
Substitutes URL placeholders, adds GET parameters
*/
func prepareRequestURL(r *AuthorizedRequest) string {
	result := strings.Replace(API_URL, "{{token}}", r.Token, 1)
	result = strings.Replace(result, "{{method_name}}", r.ApiMethod, 1)

	if (RequestMethodGET == r.RequestMethod) && (nil != r.Payload) {
		payload := r.Payload

		urlParams, _ := query.Values(payload)
		paramsString := urlParams.Encode()
		result += "?" + paramsString
	}

	return result
}

/*
*
Sends the request and returns the response
*/
func sendRequest(r *http.Request) (*http.Response, error) {
	client := &http.Client{Timeout: HttpClientTimeout}
	return client.Do(r)
}

// hideRequestURL drops the request URL, which carries the bot token, from a transport error.
func hideRequestURL(r *AuthorizedRequest, err error) error {
	result := err
	var urlErr *url.Error

	if true == errors.As(err, &urlErr) {
		result = fmt.Errorf("%s %s: %w", urlErr.Op, r.ApiMethod, urlErr.Err)
	}

	return result
}

/*
*
FIll the response general structure with the received response information
*/
func parseResponse(response *http.Response, respPayload *interface{}) ResponseInfo {
	result := ResponseInfo{}
	tgPayload := bodyToTgPayload(response, respPayload)

	result.StatusCode = response.StatusCode

	if "" != tgPayload.Description {
		result.Message = tgPayload.Description
	}

	return result
}

/*
*
Parses response body like a standard JSON Telegram response
*/
func bodyToTgPayload(response *http.Response, respPayload *interface{}) AbstractTgPayload {
	result := AbstractTgPayload{
		Result: respPayload,
	}

	body, _ := ioutil.ReadAll(response.Body)
	err := json.Unmarshal(body, &result)

	if nil != err {
		result.Result = body
	}

	return result
}
