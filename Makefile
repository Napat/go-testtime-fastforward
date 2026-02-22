.PHONY: generate test test-bad test-di test-sync test-sync-error test-godmode run run-godmode tidy

# ดึง dependencies อัตโนมัติ (รันหลังจากเขียนโค้ดเสร็จ)
tidy:
	go mod tidy

# สร้างไฟล์ Mock ทั้งโปรเจกต์
generate:
	go generate ./...

# รันโค้ด Basic Production
run:
	go run cmd/basic/main.go

# รันโค้ด GodMode
run-godmode:
	go run cmd/godmode/main.go

# รันเทสตัวที่มีปัญหา (จะเห็นว่าช้า)
test-bad:
	go test -v ./internal/service -run TestBadTask

# รันเทสตัวที่แก้ด้วย DI (เร็วปรู๊ด)
test-di:
	go test -v ./internal/service -run TestDITask

# ❌ รันเทส synctest แบบผิดวิธี (รันแล้วจะพัง เพื่อให้เห็นปัญหา)
test-sync-error:
	go test -v ./internal/service -run TestSyncTest_WrongBackgroundWorker

# ✅ รันเทส synctest ตัวที่รันผ่านและใช้งานถูกวิธี
test-sync:
	go test -v ./internal/service -run "TestSyncTest_Process|TestSyncTest_BackgroundWorker"

# ✅ รันเทส GodMode fast-forward
test-godmode:
	go test -v ./cmd/godmode -run TestRetryTimeout_GodMode

# รันเทสที่ถูกต้องทุกอย่างรวดเดียว
test: test-bad test-di test-sync test-godmode