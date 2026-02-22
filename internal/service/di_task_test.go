package service_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/Napat/go-testtime-fastforward/internal/pkg/clock/mock_clock"
	"github.com/Napat/go-testtime-fastforward/internal/service"
)

func TestDITask_Process(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockClock := mock_clock.NewMockIClock(ctrl)

	// ตั้งค่าการทำงานของ Mock ให้คาดหวังว่าจะถูกเรียกด้วย Sleep(3 * time.Second) และจะถูกเรียกแค่ 1 ครั้ง
	mockClock.EXPECT().Sleep(3 * time.Second).Times(1)

	// Inject Mock เข้าไปใน Service
	svc := service.NewDITaskService(mockClock)

	start := time.Now()
	res, err := svc.Process()
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.Equal(t, "done", res)

	// log ให้เห็นว่ามันเทสผ่านไจริงๆ และใช้เวลาไปแค่ไหน
	assert.True(t, duration < 100*time.Millisecond)
	t.Logf("DI task ใช้เวลาไปแค่: %v (นี่แหละพลังของ Fast-Forward!)", duration)
}
