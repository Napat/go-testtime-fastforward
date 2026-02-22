package service_test

import (
	"testing"
	"time"

	"github.com/Napat/go-testtime-fastforward/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestBadTask_Process(t *testing.T) {
	svc := service.NewBadTaskService()

	start := time.Now()
	res, err := svc.Process()
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.Equal(t, "done", res)

	t.Logf("Bad task ใช้เวลาไปถึง: %v (ต้องรอจริงๆ!)", duration)
}
