package copy

import (
	"context"
	"fmt"
	"sync"
)

// FanOutWorker hàng đợi async cho fan-out (16-05 Task 2): master fill →
// enqueue, worker nền gọi CopyService.FanOut. Không sync fan-out trong
// request path. Fail-closed: Enqueue khi dừng/full trả lỗi, không mất thầm —
// Stop trả phần chưa xử lý để caller retry.
type FanOutWorker struct {
	mu      sync.Mutex
	svc     *CopyService
	ch      chan MasterFillEvent
	stop    chan struct{}
	wg      sync.WaitGroup
	onDone  func(FanOutReport, error)
	running bool
}

func NewFanOutWorker(svc *CopyService, queueSize int, onDone func(FanOutReport, error)) *FanOutWorker {
	if queueSize <= 0 {
		queueSize = 64
	}
	return &FanOutWorker{svc: svc, ch: make(chan MasterFillEvent, queueSize),
		stop: make(chan struct{}), onDone: onDone}
}

// Start chạy vòng xử lý nền (gọi 1 lần).
func (w *FanOutWorker) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.running {
		return
	}
	w.running = true
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		for {
			select {
			case ev := <-w.ch:
				rep, err := w.svc.FanOut(context.Background(), ev)
				if w.onDone != nil {
					w.onDone(rep, err)
				}
			case <-w.stop:
				return
			}
		}
	}()
}

// Enqueue xếp 1 intent; dừng/full ⇒ lỗi (caller giữ lại/retry, không mất).
func (w *FanOutWorker) Enqueue(ev MasterFillEvent) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running {
		return fmt.Errorf("worker dừng: giữ intent %s để retry", ev.MasterIntentID)
	}
	select {
	case w.ch <- ev:
		return nil
	default:
		return fmt.Errorf("hàng đợi đầy: giữ intent %s để retry", ev.MasterIntentID)
	}
}

// Stop dừng worker, trả phần chưa xử lý trong hàng đợi.
func (w *FanOutWorker) Stop() []MasterFillEvent {
	w.mu.Lock()
	if w.running {
		w.running = false
		close(w.stop)
	}
	w.mu.Unlock()
	w.wg.Wait()
	var left []MasterFillEvent
	for {
		select {
		case ev := <-w.ch:
			left = append(left, ev)
		default:
			return left
		}
	}
}
