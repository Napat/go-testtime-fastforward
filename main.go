package main

import (
	"fmt"
	"log"

	"github.com/Napat/go-testtime-fastforward/internal/pkg/clock"
	"github.com/Napat/go-testtime-fastforward/internal/service"
)

func main() {
	// 1. สร้างของจริง (Real Implementation) ที่เรียกใช้เวลาของระบบปฏิบัติการจริงๆ
	realClock := clock.NewRealClock()

	// 2. ฉีดของจริงเข้าไปใน Service
	svc := service.NewDITaskService(realClock)

	fmt.Println("🚀 Starting process... (It will take 3 seconds in real life)")

	// 3. เรียกใช้งาน
	res, err := svc.Process()
	if err != nil {
		log.Fatalf("Process failed: %v", err)
	}

	fmt.Printf("✅ Process result: %s\n", res)
}
