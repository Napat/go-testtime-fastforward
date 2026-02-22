package service_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/Napat/go-testtime-fastforward/internal/service"
	"github.com/stretchr/testify/assert"
)

// ---------------------------------------------------
// 1. เคสการใช้งานจริง
// ---------------------------------------------------
func TestSyncTest_Process(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := service.NewBadTaskService()
		start := time.Now()

		// 3 วินาทีที่รออยู่ใน Process() จะถูกสคิปข้ามไปทันที!
		res, err := svc.Process()
		duration := time.Since(start)

		assert.NoError(t, err)
		assert.Equal(t, "done", res)
		assert.Equal(t, 3*time.Second, duration)
		t.Logf("Synctest ข้ามเวลาไป 3 วินาทีแบบไม่ต้องรอ")
	})
}

// ---------------------------------------------------
// ❌ 2. หลุมพราง: ใช้ synctest.Wait() ผิดวิธี
// ---------------------------------------------------
func TestSyncTest_WrongBackgroundWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := false

		go func() {
			time.Sleep(5 * time.Second)
			done = true
		}()

		// Wait() ไม่ได้รอให้ Goroutine ทำงานจนเสร็จ
		// มันแค่รอให้ Goroutine "เข้าสู่สถานะ Blocked"
		// ซึ่งพอ Sleep ปุ๊บ มันก็ถือว่า Blocked แล้ว และจะทำให้ไม่ได้การันตีว่า done จะเป็น true หรือไม่
		synctest.Wait()

		// จุดนี้ done ยังเป็น false อยู่ เทสจะพัง
		assert.True(t, done)
	})
}

// ---------------------------------------------------
// ✅ 3. วิธีแก้: ใช้ Channel รอให้งานเสร็จอย่างถูกต้อง
// ---------------------------------------------------
func TestSyncTest_ExampleWithBackgroundWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := false

		// 1. สร้าง Channel เพื่อใช้ส่งสัญญาณบอกตัวหลักว่างานเสร็จแล้ว
		ch := make(chan struct{})

		go func() {
			time.Sleep(5 * time.Second)
			done = true
			close(ch) // ปิด Channel เพื่อส่งสัญญาณว่างานเสร็จแล้ว
		}()

		// 3. สั่งให้ตัวหลัก "รอ" จนกว่า Channel จะถูกปิด
		// จังหวะนี้แหละที่ตัวย่อยก็รอ (Sleep) ตัวหลักก็รอ (Channel)
		// synctest จะเห็นว่า Blocked ทั้งคู่ มันเลยเร่งเวลาข้าม 5 วินาทีให้ทันที!
		<-ch

		assert.True(t, done)
		t.Logf("Goroutine ทำงานเสร็จสมบูรณ์ ไม่มีอาการค้างใน Bubble แล้ว")
	})
}
