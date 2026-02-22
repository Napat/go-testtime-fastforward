package main_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	main "github.com/Napat/go-testtime-fastforward/cmd/godmode"

	"github.com/stretchr/testify/assert"
)

// ตัวจำลองเน็ตช้า (โหลด 10 วินาที)
type SlowClient struct {
	callCount int
}

func (c *SlowClient) Get(ctx context.Context, url string) error {
	c.callCount++
	// รอ 10 วิ (จำลองเน็ตช้า) หรือรอจนกว่า Context จะถูกยกเลิก (Timeout)
	select {
	case <-time.After(10 * time.Second):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestRetryTimeout_GodMode(t *testing.T) {
	// 1. สร้าง "ไทม์แมชชีน" (Time Bubble) ด้วย synctest
	synctest.Test(t, func(t *testing.T) {
		client := &SlowClient{}
		processor := main.NewRssProcessor(client)

		done := make(chan struct{})

		// 2. รันโปรแกรมใน Goroutine
		go func() {
			_ = processor.Process("http://slow.com", "out.txt")
			close(done)
		}()

		// 3. รอให้ Goroutine เข้าสู่สถานะ "รอ/Sleep"
		synctest.Wait()
		assert.Equal(t, 1, client.callCount) // เพิ่งเริ่มทำครั้งแรก

		// ⏩ 4. Fast-forward 6 วินาที!
		// สิ่งที่เกิดขึ้นในช่วง 6 วิ
		// - วิที่ 5: Context Timeout -> ยกเลิกการโหลดครั้งที่ 1
		// - วิที่ 5-6: โปรแกรมหลัก time.Sleep(1s) เพื่อรอ Retry
		// - วิที่ 6: เริ่มการโหลดครั้งที่ 2 (callCount จะขยับเป็น 2)
		time.Sleep(6 * time.Second)
		synctest.Wait()
		assert.Equal(t, 2, client.callCount)

		// ⏩ Fast-forward 6 วินาที (รวมเป็น 12s)
		time.Sleep(6 * time.Second)
		synctest.Wait()
		assert.Equal(t, 3, client.callCount)

		// ⏩ Fast-forward 6 วินาที (รวมเป็น 18s) เพื่อให้จบโควต้า 3 ครั้ง
		time.Sleep(6 * time.Second)
		synctest.Wait()

		// 5. ตรวจสอบว่าโปรแกรมจบการทำงานจริงๆ ไม่ค้าง (No Deadlock)
		select {
		case <-done:
			t.Log("✅ โปรแกรมทำงานเสร็จสิ้นตามที่คาดหวัง")
		default:
			t.Errorf("Program should have finished by now")
		}
	})
}
