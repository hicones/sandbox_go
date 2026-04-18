package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/hicones/sandbox-go/internal/mocks"
	"github.com/hicones/sandbox-go/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleExecute_Success(t *testing.T) {
	app := fiber.New()
	mockRepo := new(mocks.MockRepository)
	mockQueue := new(mocks.MockQueue)
	server := NewServer(mockRepo, mockQueue)
	server.SetupRoutes(app)

	reqBody := models.ExecuteRequest{
		Language: models.Python,
		Code:     "print('hello')",
	}
	body, _ := json.Marshal(reqBody)

	mockRepo.On("CreateJob", mock.Anything, mock.AnythingOfType("*models.Job")).Return(nil)
	mockQueue.On("Push", mock.Anything, mock.AnythingOfType("string")).Return(nil)

	req := httptest.NewRequest("POST", "/execute", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusAccepted, resp.StatusCode)
	
	var res models.ExecuteResponse
	json.NewDecoder(resp.Body).Decode(&res)
	assert.NotEmpty(t, res.JobID)

	mockRepo.AssertExpectations(t)
	mockQueue.AssertExpectations(t)
}

func TestHandleGetStatus_Success(t *testing.T) {
	app := fiber.New()
	mockRepo := new(mocks.MockRepository)
	server := NewServer(mockRepo, nil)
	server.SetupRoutes(app)

	jobID := "test-id"
	job := &models.Job{
		ID:     jobID,
		Status: models.Pending,
	}

	mockRepo.On("GetJob", mock.Anything, jobID).Return(job, nil)

	req := httptest.NewRequest("GET", "/status/"+jobID, nil)
	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var res map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&res)
	assert.Equal(t, jobID, res["id"])
	assert.Equal(t, string(models.Pending), res["status"])

	mockRepo.AssertExpectations(t)
}

func TestHandleGetResult_Success(t *testing.T) {
	app := fiber.New()
	mockRepo := new(mocks.MockRepository)
	server := NewServer(mockRepo, nil)
	server.SetupRoutes(app)

	jobID := "test-id"
	job := &models.Job{
		ID:     jobID,
		Status: models.Completed,
		Output: "success",
	}

	mockRepo.On("GetJob", mock.Anything, jobID).Return(job, nil)

	req := httptest.NewRequest("GET", "/result/"+jobID, nil)
	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var res models.Job
	json.NewDecoder(resp.Body).Decode(&res)
	assert.Equal(t, jobID, res.ID)
	assert.Equal(t, "success", res.Output)

	mockRepo.AssertExpectations(t)
}

func TestHandleGetResult_NotFound(t *testing.T) {
	app := fiber.New()
	mockRepo := new(mocks.MockRepository)
	server := NewServer(mockRepo, nil)
	server.SetupRoutes(app)

	mockRepo.On("GetJob", mock.Anything, "missing").Return(nil, io.EOF)

	req := httptest.NewRequest("GET", "/result/missing", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}
