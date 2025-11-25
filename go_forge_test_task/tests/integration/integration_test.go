package integration

import (
	"net/http"
	"testing"

	"github.com/Sugyk/go_forge_test_task/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestNumberAdd(t *testing.T) {
	reqs := []struct {
		req          models.NumberAddRequest
		expectedResp models.NumberAddResponse
		status       int
	}{
		{
			req: models.NumberAddRequest{
				Value: 5,
			},
			expectedResp: models.NumberAddResponse{
				Numbers: []int{5},
			},
			status: http.StatusCreated,
		},
		{
			req: models.NumberAddRequest{
				Value: 1,
			},
			expectedResp: models.NumberAddResponse{
				Numbers: []int{1, 5},
			},
			status: http.StatusCreated,
		},
		{
			req: models.NumberAddRequest{
				Value: 3,
			},
			expectedResp: models.NumberAddResponse{
				Numbers: []int{1, 3, 5},
			},
			status: http.StatusCreated,
		},
		{
			req: models.NumberAddRequest{
				Value: -1,
			},
			expectedResp: models.NumberAddResponse{
				Numbers: []int{-1, 1, 3, 5},
			},
			status: http.StatusCreated,
		},
		{
			req: models.NumberAddRequest{
				Value: 3,
			},
			expectedResp: models.NumberAddResponse{
				Numbers: []int{-1, 1, 3, 3, 5},
			},
			status: http.StatusCreated,
		},
	}
	for _, iteration := range reqs {
		resp, body := DoPOST(t, "/numbers/add", iteration.req, nil)
		defer resp.Body.Close()
		AssertStatusCode(t, resp, http.StatusCreated)
		var addResp models.NumberAddResponse
		UnmarshalJSON(t, body, &addResp)
		AssertStatusCode(t, resp, http.StatusCreated)
		assert.Equal(t, addResp.Numbers, iteration.expectedResp.Numbers)
	}
}
