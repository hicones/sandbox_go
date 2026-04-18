package worker

import (
	"context"
	"testing"

	"github.com/hicones/sandbox-go/internal/executor"
	"github.com/hicones/sandbox-go/internal/mocks"
	"github.com/hicones/sandbox-go/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProcessJob_Success(t *testing.T) {
	mockRepo := new(mocks.MockRepository)
	mockQueue := new(mocks.MockQueue)
	mockExec := new(mocks.MockExecutor)
	mockDeadQueue := new(mocks.MockDeadLetterQueue)
	processor := NewProcessor(mockRepo, mockQueue, mockExec, mockDeadQueue)

	jobID := "job-123"
	job := &models.Job{
		ID:       jobID,
		Language: models.Python,
		Code:     "print(1)",
	}

	execResult := &executor.Result{
		Status:   models.Completed,
		Output:   "1\n",
		Duration: 0.1,
	}

	// Expectations
	mockRepo.On("GetJob", mock.Anything, jobID).Return(job, nil)
	mockRepo.On("UpdateJob", mock.Anything, mock.MatchedBy(func(j *models.Job) bool {
		return j.Status == models.Running
	})).Return(nil).Once()
	
	mockExec.On("Execute", mock.Anything, job).Return(execResult, nil)
	
	mockRepo.On("UpdateJob", mock.Anything, mock.MatchedBy(func(j *models.Job) bool {
		return j.Status == models.Completed && j.Output == "1\n"
	})).Return(nil).Once()

	// Dead queue should not be called for successful jobs
	mockDeadQueue.On("Push", mock.Anything, jobID).Return(nil)

	// Run
	processor.processJob(context.Background(), jobID)

	// Assertions
	mockRepo.AssertExpectations(t)
	mockExec.AssertExpectations(t)
	assert.Equal(t, models.Completed, job.Status)
}

func TestProcessJob_ExecutorError(t *testing.T) {
	mockRepo := new(mocks.MockRepository)
	mockQueue := new(mocks.MockQueue)
	mockExec := new(mocks.MockExecutor)
	mockDeadQueue := new(mocks.MockDeadLetterQueue)
	processor := NewProcessor(mockRepo, mockQueue, mockExec, mockDeadQueue)

	jobID := "job-err"
	job := &models.Job{ID: jobID}

	mockRepo.On("GetJob", mock.Anything, jobID).Return(job, nil)
	mockRepo.On("UpdateJob", mock.Anything, mock.Anything).Return(nil)
	
	mockExec.On("Execute", mock.Anything, job).Return(nil, assert.AnError)
	
	mockRepo.On("UpdateJob", mock.Anything, mock.MatchedBy(func(j *models.Job) bool {
		return j.Status == models.Failed
	})).Return(nil)

	// Dead queue should be called for failed jobs
	mockDeadQueue.On("Push", mock.Anything, jobID).Return(nil)

	processor.processJob(context.Background(), jobID)

	mockRepo.AssertExpectations(t)
	mockExec.AssertExpectations(t)
	mockDeadQueue.AssertExpectations(t)
}
