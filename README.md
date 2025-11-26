# Go PProf 实战 Demo

## 场景模拟

### case1: CPU 飙升

```go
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
```

运行一段时间后，执行：

```shell
go tool pprof http://localhost:6060/debug/pprof/profile\?seconds\=10
```

等待采集后使用 `top` 命令：

```shell
Fetching profile over HTTP from http://localhost:6060/debug/pprof/profile?seconds=10
Saved profile in /Users/hedon/pprof/pprof.main.samples.cpu.001.pb.gz
File: main
Type: cpu
Time: 2025-11-26 16:50:27 CST
Duration: 10.21s, Total samples = 72.96s (714.44%)
Entering interactive mode (type "help" for commands, "o" for options)
(pprof) top
Showing nodes accounting for 72.96s, 100% of 72.96s total
      flat  flat%   sum%        cum   cum%
    66.84s 91.61% 91.61%     72.96s   100%  main.case1_cpuSpike.func1
     6.12s  8.39%   100%      6.12s  8.39%  runtime.asyncPreempt
(pprof) 
```

可以发现大量的 CPU 都花在 `main.case1_cpuSpike.func1` 上。





### case2: 内存泄露

```go
var leakSlice []string

func case2_memoryLeak() {
	// 模拟内存泄漏
	go func() {
		for {
			// 每次追加 1MB 的字符串，且永远不释放
			leakSlice = append(leakSlice, string(make([]byte, 1024*1024)))
			time.Sleep(100 * time.Millisecond)
		}
	}()
}
```

运行一段时间后，执行：

```shel
go tool pprof http://localhost:6060/debug/pprof/heap
```

执行 `top` 命令：

```shell
(pprof) top
Showing nodes accounting for 127.56MB, 100% of 127.56MB total
Dropped 2 nodes (cum <= 0.64MB)
      flat  flat%   sum%        cum   cum%
  126.06MB 98.82% 98.82%   126.06MB 98.82%  main.case2_memoryLeak.func1
    1.50MB  1.18%   100%     1.50MB  1.18%  runtime.allocm
         0     0%   100%        1MB  0.79%  runtime.mstart
         0     0%   100%        1MB  0.79%  runtime.mstart0
         0     0%   100%        1MB  0.79%  runtime.mstart1
         0     0%   100%     1.50MB  1.18%  runtime.newm
         0     0%   100%     1.50MB  1.18%  runtime.resetspinning
         0     0%   100%     1.50MB  1.18%  runtime.schedule
         0     0%   100%     1.50MB  1.18%  runtime.startm
         0     0%   100%     1.50MB  1.18%  runtime.wakep
```

可以发现绝大部分内存都是 `main.case2_memoryLeak.func1` 函数分配的。



### case3: 协程泄露

```go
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
```

运行一段时间后，执行：

```shel
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

执行 `top` 命令：

```shell
(pprof) top
Showing nodes accounting for 6232, 100% of 6233 total
Dropped 30 nodes (cum <= 31)
      flat  flat%   sum%        cum   cum%
      6232   100%   100%       6232   100%  runtime.gopark
         0     0%   100%       6217 99.74%  main.case3_goroutineLeak.func1.1
         0     0%   100%       6230   100%  time.Sleep
```

会看到 `runtime.gopark` 占用了绝大多数，且 Goroutine 数量非常多。





### case4: 锁竞争

```go
func main() {
	// ...
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	// ...
}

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
```

运行一段时间后，执行：

```shel
go tool pprof http://localhost:6060/debug/pprof/block
```

执行 `top` 命令：

```shell
(pprof) top
Showing nodes accounting for 217.96s, 100% of 217.96s total
Dropped 5 nodes (cum <= 1.09s)
      flat  flat%   sum%        cum   cum%
   217.96s   100%   100%    217.96s   100%  sync.(*Mutex).Lock (inline)
         0     0%   100%    101.27s 46.46%  main.case4_lockRace.func1
         0     0%   100%    116.69s 53.54%  main.case4_lockRace.func2
```

会看到耗时主要在 `sync.(*Mutex).Lock` 上。





## 核心命令

重点掌握以下 4 个命令的使用场景：

1. **`top` / `top10`**: 显示消耗资源最多的前 10 个函数。
2. **`list 函数名`**: 能够直接列出该函数的源代码，并标注每一行代码消耗了多少资源。
3. **`web` (或使用 `-http=:8080`)**: 生成调用关系图或火焰图。
4. **`inuse_space` vs `alloc_space` (仅针对 Heap)**: `inuse` 是当前还在用的（查泄漏），`alloc` 是历史上分配过的（查 GC 压力）。
