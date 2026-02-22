package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
)

// 1. กำหนด Interface สำหรับ HTTP Client
type HTTPClient interface {
	Get(ctx context.Context, url string) error
}

// 2. สร้างตัวประมวลผล (Processor)
type RssProcessor struct {
	client HTTPClient
}

func NewRssProcessor(client HTTPClient) *RssProcessor {
	return &RssProcessor{client: client}
}

// 3. ลอจิกหลัก: โหลดข้อมูล ถ้าเกิน 5 วิให้ตัดทิ้ง และรอ 1 วิเพื่อลองใหม่ (ทำสูงสุด 3 ครั้ง)
func (p *RssProcessor) Process(url, outFile string) error {
	const maxRetries = 3

	for attempt := 1; attempt <= maxRetries; attempt++ {
		log.Printf("Attempt %d: เริ่มดึงข้อมูลจาก %s", attempt, url)

		// ตั้งเวลา Timeout ที่ 5 วินาที
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := p.client.Get(ctx, url)
		cancel()

		if err == nil {
			log.Printf("Attempt %d: สำเร็จ!", attempt)
			return nil // สำเร็จ!
		}

		if errors.Is(err, context.DeadlineExceeded) {
			log.Printf("Attempt %d: หมดเวลา (Timeout)! รอ 1 วินาทีก่อนลองใหม่...", attempt)
			if attempt < maxRetries {
				time.Sleep(1 * time.Second) // รอ 1 วิ ก่อนลองใหม่
			}
			continue
		}

		log.Printf("Attempt %d: พังด้วยสาเหตุอื่น: %v", attempt, err)
		return err
	}
	return fmt.Errorf("ล้มเหลวหลังจากการพยายาม %d ครั้ง", maxRetries)
}

// =====================================================================

// 4. สร้าง Client จำลองสำหรับใช้งานจริง (สมมติว่าเน็ตช้ามาก ใช้เวลาโหลด 10 วิ)
type RealSlowClient struct{}

func (c *RealSlowClient) Get(ctx context.Context, url string) error {
	log.Printf("  [Client] กำลังพยายามเชื่อมต่อ... (สมมติว่าปกติต้องใช้เวลา 10 วินาทีถึงจะเสร็จ)")

	select {
	case <-time.After(10 * time.Second):
		log.Printf("  [Client] โหลดเสร็จแล้ว!")
		return nil
	case <-ctx.Done():
		log.Printf("  [Client] ถูกยกเลิกกลางคัน เพราะ: %v", ctx.Err())
		return ctx.Err()
	}
}

// 5. ฟังก์ชัน Main สำหรับรันทดสอบบนโลกจริง
func main() {
	log.Println("=== เริ่มการทำงานแบบเวลาจริง (Real Time) ===")
	startTime := time.Now()

	// สร้าง Client และ Processor
	client := &RealSlowClient{}
	processor := NewRssProcessor(client)

	// สั่งรันโปรแกรม
	err := processor.Process("http://slow.com", "out.txt")

	// สรุปผลการทำงาน
	duration := time.Since(startTime)
	fmt.Println("--------------------------------------------------")
	if err != nil {
		log.Printf("จบการทำงานแบบมี Error: %v", err)
	} else {
		log.Println("จบการทำงานสำเร็จ!")
	}
	log.Printf("=== ใช้เวลาไปทั้งหมด: %v ===", duration)
}
