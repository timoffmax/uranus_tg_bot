package message

import (
	"fmt"
	"github.com/timoffmax/vocabulary-bot/model/api/request"
	"github.com/timoffmax/vocabulary-bot/model/api/request/payload"
	"github.com/timoffmax/vocabulary-bot/model/api/response"
	"net/http"
)

const RouteGetUpdates = "getUpdates"

type GetUpdates struct {
	Payload         payload.TgPlGetUpdates
	ResponsePayload *response.TgUpdates
	Request         request.AuthorizedRequest
	Err             error
}

func NewGetUpdates(payload payload.TgPlGetUpdates) *GetUpdates {
	reqRespInfo := &GetUpdates{
		Request: request.AuthorizedRequest{
			ApiMethod:     RouteGetUpdates,
			RequestMethod: request.RequestMethodGET,
			Payload:       payload,
		},
		ResponsePayload: &response.TgUpdates{},
	}

	reqRespInfo.send()

	return reqRespInfo
}

// send fetches the updates and stores a transport error or a non-200 answer in Err.
func (service *GetUpdates) send() *response.TgUpdates {
	info, err := service.Request.Send(service.ResponsePayload)
	service.Err = err
	isHttpError := ((nil == err) && (http.StatusOK != info.StatusCode))

	if true == isHttpError {
		service.Err = fmt.Errorf("%s answered %d: %s", RouteGetUpdates, info.StatusCode, info.Message)
	}

	return service.ResponsePayload
}
