package main

import (
	"log"
	"net/http"
	_ "net/http/pprof" // 👈 关键：引入这个包，自动注册路由
	"runtime"
	"sync"
	"time"
)

func main() {
	// 1. 启动 pprof 监控服务器 (后台运行)
	go func() {
		log.Println("Pprof server running at :6060")
		log.Println(http.ListenAndServe(":6060", nil))
	}()

	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	// 2. 模拟业务逻辑 (在这里注入各种 Bug)
	for {
		// case1_cpuSpike()
		// case2_memoryLeak()
		// case3_goroutineLeak()
		case4_lockRace()
		time.Sleep(1 * time.Second)
	}
}

// 场景1：CPU 飙升，模拟 CPU 密集型任务
func case1_cpuSpike() {
	go func() {
		for {
			var n int
			for i := 0; i < 10000000; i++ {
				n += i
			}
		}
	}()
}

var leakSlice []string

// 场景2：内存泄露
func case2_memoryLeak() {
	go func() {
		for {
			// 每次追加 1MB 的字符串，且永远不释放
			leakSlice = append(leakSlice, string(make([]byte, 1024*1024)))
			time.Sleep(100 * time.Millisecond)
		}
	}()
}

// 场景3：协程泄露
func case3_goroutineLeak() {
	go func() {
		for {
			go func() {
				time.Sleep(1 * time.Hour) // 模拟阻塞，永远退不出
			}()
			time.Sleep(10 * time.Millisecond)
		}
	}()
}

var mu sync.Mutex

func case4_lockRace() {
	go func() {
		for {
			mu.Lock()
			time.Sleep(100 * time.Millisecond) // 持有锁太久
			mu.Unlock()
		}
	}()
	go func() {
		for {
			mu.Lock() // 这里会被阻塞很久
			time.Sleep(10 * time.Millisecond)
			mu.Unlock()
		}
	}()
}
