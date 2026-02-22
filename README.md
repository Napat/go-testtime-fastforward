# เขียน Golang ให้ข้ามเวลาได้!! เทคนิค Test โค้ดที่ติด time.Sleep (อัปเดต Go 1.25)

ปัญหาชวนปวดหัวอย่างหนึ่งเวลาเขียน Unit Test ใน Golang คือโค้ดที่มีการใช้ time.Sleep หรือไปผูกติดกับ time.Now() เพราะมันทำให้การรันเทสช้าลงอย่างเห็นได้ชัด ลองนึกภาพว่าเรามีเทสเคสสัก 100 ตัวที่ต้องรอตัวละ 3 วินาที CI/CD Pipeline ของเราคงใช้เวลาเป็นชาติกว่าจะรันผ่าน

บทความนี้เราจะมาดูเทคนิคการทำ Time-Travel (ย้อน/ข้ามเวลา) เพื่อแก้ปัญหานี้กัน โดยแบ่งออกเป็น 2 ท่าหลักๆ คือ ท่ามาตรฐานระดับสถาปัตยกรรม (IoC & DI) และท่าใหม่ล่าสุดที่เป็น General Feature แล้วใน Go 1.25 อย่าง testing/synctest

---

🛠️ 1. เตรียมโปรเจกต์ (Project Setup)
มาเริ่มสร้างโปรเจกต์ใหม่กันก่อน เปิด Terminal ขึ้นมาแล้วรันคำสั่งพวกนี้ตามลำดับได้เลย

```bash
# สร้างโฟลเดอร์และเข้าไปที่โปรเจกต์
mkdir go-testtime-fastforward
cd go-testtime-fastforward

# Init Go Module
go mod init github.com/Napat/go-testtime-fastforward
```

เพื่อความสะดวกในการรันคำสั่งต่างๆ เราจะสร้างไฟล์ Makefile ไว้ที่ Root ของโปรเจกต์ เอาไว้รันคำสั่งยาวๆ ได้ด้วยการพิมพ์สั้นๆ

ไฟล์: Makefile

```makefile
.PHONY: generate test test-bad test-di test-sync test-sync-error run tidy

# ดึง dependencies อัตโนมัติ (รันหลังจากเขียนโค้ดเสร็จ)
tidy:
  go mod tidy

# สร้างไฟล์ Mock ทั้งโปรเจกต์
generate:
  go generate ./...

# รันโค้ดบน Production (ของจริง)
run:
  go run main.go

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

# รันเทสที่ถูกต้องทุกอย่างรวดเดียว
test: test-bad test-di test-sync
```

---

🛑 2. ปัญหาที่แท้จริง: โค้ดที่ผูกติดกับเวลา (Tightly Coupled Code)
ลองดูโค้ดตัวอย่างนี้ สมมติว่าเรามี Service ที่ต้องจำลองการรอเวลาประมวลผล 3 วินาที

ไฟล์: internal/service/bad_task.go

```go
package service

import "time"

type BadTaskService struct{}

func NewBadTaskService() *BadTaskService {
  return &BadTaskService{}
}

func (s *BadTaskService) Process() (string, error) {
  // ปัญหา: โค้ดนี้ผูกมัดกับ package time โดยตรง (Tightly Coupled)
  time.Sleep(3 * time.Second)
  return "done", nil
}
```

ถ้าเราเขียนเทสให้ฟังก์ชันนี้ แล้วจับเวลาดู จะพบว่าระบบต้องค้างไป 3 วินาทีเต็มๆ กว่าเทสจะรันจบ นี่แหละคือสิ่งที่เรายอมให้เกิดขึ้นในโปรเจกต์ระดับโปรดักชันไม่ได้ cicd pipeline ของเราจะช้ามาก

---

🏛️ 3. ทางแก้ที่ 1: วิถี Architect ด้วย IoC และ DI (The Classic Way)
การจะแก้ปัญหานี้แบบยั่งยืน เราต้องเข้าใจแนวคิดพื้นฐาน 2 อย่างนี้ก่อน

IoC (Inversion of Control): คือหลักการออกแบบที่บอกว่า "โครงสร้างข้อมูล (Struct) ของเรา ไม่ควรไปสร้างหรือจัดการของระดับล่างๆ ด้วยตัวเอง (เช่น การจัดการเวลา หรือการต่อ Database) แต่ควรให้ระบบภายนอกเป็นคนจัดการ แล้วโยนเข้ามาให้เราใช้แทน" พูดง่ายๆ คือการกลับทิศทาง(Inversion)จากการควบคุมภายในในแบบดั้งเดิมเป็นให้ภายนอกเป็นคนทำนั่นเอง

DI (Dependency Injection): เป็น "เทคนิค" ในการทำ IoC ให้เกิดขึ้นจริง โดยเราจะ "ฉีด" สิ่งที่คลาสต้องการ (ในที่นี้คือตัวจัดการเวลา) เข้าไปผ่านทาง Constructor (ฟังก์ชัน New...)

แทนที่จะเรียกใช้ time ตรงๆ เราจะสร้าง Interface มาคั่นไว้

ไฟล์: internal/pkg/clock/clock.go

```go
package clock

import "time"

//go:generate mockgen -source=./clock.go -destination=./mock_clock/clock_mock.go -package=mock_clock

// IClock คือ Interface สำหรับจัดการเวลา เอาไว้ครอบ time ปกติ
type IClock interface {
  Now() time.Time
  Sleep(d time.Duration)
}

// RealClock คือตัวจัดการเวลาที่จะใช้รันจริงบน Production
type RealClock struct{}

func NewRealClock() *RealClock             { return &RealClock{} }
func (c *RealClock) Now() time.Time        { return time.Now() }
func (c *RealClock) Sleep(d time.Duration) { time.Sleep(d) }
```

จากนั้นปรับ Service ให้รับ IClock เข้าไปแทนการเรียก time เปล่าๆ

ไฟล์: internal/service/di_task.go

```go
package service

import (
  "time"

  "github.com/Napat/go-testtime-fastforward/internal/pkg/clock"
)

type DITaskService struct {
  clock clock.IClock // เก็บ Dependency ไว้ใน Struct
}

// Inject Dependency เข้ามาตอนสร้าง Struct
func NewDITaskService(clock clock.IClock) *DITaskService {
  return &DITaskService{clock: clock}
}

func (s *DITaskService) Process() (string, error) {
  // เรียกใช้ Sleep ผ่าน Interface แทน time.Sleep() ตรงๆ
  s.clock.Sleep(3 * time.Second)
  return "done", nil
}
```

คราวนี้มาถึงหัวใจสำคัญของการเขียนเทสสำหรับท่านี้

ไฟล์: internal/service/di_task_test.go

```go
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
```

💡 แวะอธิบายความหมายของ mockClock.EXPECT().Sleep(3 * time.Second).Times(1)
เวลาเพิ่งเริ่มเขียน Mock หลายคนมักจะงงกับบรรทัดนี้ มันไม่ได้แปลแค่ว่า "ถ้าเรียก Sleep ให้คืนค่ากลับนะ" แต่มันคือการ Assert (ตรวจสอบพฤติกรรม) อย่างเข้มงวด

.EXPECT(): คือการบอกว่า "จงคาดหวังว่าพฤติกรรมนี้จะต้องเกิดขึ้น"

.Sleep(3 * time.Second): ระบุเลยว่าฟังก์ชันไหนต้องโดนเรียก และ พารามิเตอร์ที่ส่งเข้ามาต้องเป็น 3 * time.Second เป๊ะๆ ด้วย! ถ้าโค้ดจริงเผลอส่งไป 2 วินาที เทสตัวนี้จะพังทันที

.Times(1): เลข 1 ตัวนี้มีความหมายมาก! มันคือการบังคับว่า "ฟังก์ชันนี้ต้องถูกเรียกใช้งาน 1 ครั้งถ้วน" ถ้าเรียก 0 ครั้ง หรือเรียกซ้ำ 2 ครั้ง เทสจะพังทันที การใส่ .Times(1) จึงเป็นการการันตีว่า โลจิกของเราทำงานได้ถูกต้องเป๊ะๆ ไม่ขาดไม่เกินนั่นเอง

---

🪄 4. ทางแก้ที่ 2: เวทมนตร์จาก Go 1.25 ด้วย testing/synctest
ใน Go 1.25 มีฟีเจอร์อย่าง testing/synctest เข้ามา มันจะสร้าง "Bubble" (ฟองสบู่แห่งเวลา) ขึ้นมาครอบเทส ภายในนี้แพ็กเกจ time ทั้งหมดจะเปลี่ยนไปใช้นาฬิกาจำลอง และจะ Fast-forward ข้ามเวลาทันทีที่ระบบมองว่า Goroutine โดน Blocked

มาดูโค้ดไฟล์เทสตัวสุดท้าย ที่ผมใส่มาให้ครบทั้งเคสพื้นฐาน, เคสที่เขียนผิดจนพัง (Gotcha!), และเคสที่แก้ไขแล้ว

ไฟล์: internal/service/synctest_task_test.go

```go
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
```

⚠️ มาลองรันตัวที่พังกันดู
ลองรันคำสั่ง make test-sync-error จะพบกับ Error หน้าตาแบบนี้

```Plaintext
=== RUN   TestSyncTest_WrongBackgroundWorker
    synctest_task_test.go:49: 
                Error Trace:    /go-testtime-fastforward/internal/service/synctest_task_test.go:49
                Error:          Should be true
                Test:           TestSyncTest_WrongBackgroundWorker
--- FAIL: TestSyncTest_WrongBackgroundWorker (0.00s)
panic: deadlock: main bubble goroutine has exited but blocked goroutines remain [recovered, repanicked]
...
```

เกิดอะไรขึ้น?

พอ Goroutine ย่อยสั่ง time.Sleep มันเลยเข้าสู่โหมด Blocked

ตัวหลักที่เรียก synctest.Wait() เห็นว่าตัวย่อย Blocked แล้ว มันเลยเลิกรอ และรันบรรทัดต่อไปทันที ทำให้ assert.True เฟล

ปรากฏว่าเทสหลักจบแล้ว แต่ Goroutine ย่อยยังหลับค้างอยู่ใน Bubble ระบบก็เลยส่ง panic: deadlock ออกมาเพื่อป้องกัน Goroutine Leak

✅ รันตัวที่ถูกต้อง
ทีนี้ลองรันคำสั่ง make test-sync (ซึ่งจะรันเฉพาะฟังก์ชันที่ถูกต้อง) คุณจะพบว่ามันรันผ่านฉลุยในเวลา 0.00s ทะลวงกำแพง 5 วินาทีไปอย่างสวยงาม นี่คือความทรงพลังของการใช้ Channel ควบคู่กับ synctest

---

🚀 5. รันจริงบน Production (Bringing It All Together)
เราเขียนเทสกันมาเยอะแล้ว ทีนี้มาดูตอนเอาโค้ด DI ไปใช้งานจริงกันบ้าง

ไฟล์: main.go (สร้างไว้ที่ Root ของโปรเจกต์)

```go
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
```

⚙️ ขั้นตอนการรัน step ทั้งหมดดู

```bash
# 1. ให้ Go จัดการดาวน์โหลดแพ็กเกจทุกอย่างที่เราเรียกใช้ในโค้ดให้แบบอัตโนมัติ
make tidy 

# 2. ให้ Go สร้างไฟล์ Mock เตรียมไว้สำหรับการเทส
make generate 

# 3. ลองรันเทสตัวที่มีปัญหา (ดูสิว่ามันค้างไป 3 วิ)
make test-bad

# 4. ลองรันเทสด้วยท่า DI (เร็วปรู๊ด)
make test-di 

# 5. ลองรันท่า synctest แบบผิดๆ (ดูหน้าตาตอนมัน Panic)
make test-sync-error

# 6. ลองรันท่า synctest แบบถูกวิธี (เร็วปรู๊ดแถมโค้ดคลีน)
make test-sync 

# 7. ลองรันของจริง (จะเห็นว่าบนโปรดักชันมันก็ยังหน่วง 3 วินาทีจริงๆ ตามสเปก)
make run
```

ลองเอาเทคนิคนี้ไปใช้ในโปรเจกต์ของคุณดู เวลาที่ใช้รัน CI/CD จะได้ไม่ต้องกรีดร้องจากการต้องรอ test ที่ติด time.Sleep อีกต่อไป!
