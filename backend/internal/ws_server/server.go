package ws_server

import (
	"context"
	"rustpbx-backend/config"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pkg/errors"
)

type Task struct {
	Handler func(args ...interface{}) error
	Args    []interface{}
}

type Server struct {
	mutex              sync.Mutex
	Clients            map[string]*Client
	taskQueues         []chan Task
	workerCount        int
	queueCount         int
	queueIndex         uint64
	workers            [][]context.CancelFunc // 队列对应的取消context
	minWorkersPerQueue int                    // 每个队列最少协程数
	maxWorkersPerQueue int                    // 每个队列最多协程数
}

var WsServer *Server

func InitServer() {
	if WsServer != nil {
		return
	}

	poolConfig := config.GetConfig().ServerPool

	WsServer = &Server{
		mutex:              sync.Mutex{},
		Clients:            map[string]*Client{},
		taskQueues:         make([]chan Task, poolConfig.QueueCount),
		workerCount:        poolConfig.WorkerCount,
		queueCount:         poolConfig.QueueCount,
		queueIndex:         0,
		workers:            make([][]context.CancelFunc, poolConfig.WorkerCount),
		minWorkersPerQueue: poolConfig.MinWorkersPerQueue,
		maxWorkersPerQueue: poolConfig.MaxWorkersPerQueue,
	}

	for i := 0; i < WsServer.queueCount; i++ {
		WsServer.taskQueues[i] = make(chan Task, 200) // 每个队列的缓冲区大小为100
	}

	WsServer.initWorkerPool()
	go WsServer.monitor()
}

func GetServerInstance() *Server {
	if WsServer == nil {
		InitServer()
	}
	return WsServer
}

func (s *Server) AddTask(task Task) error {
	index := atomic.AddUint64(&s.queueIndex, 1) - 1
	queueIndex := int(index) % s.queueCount

	select {
	case s.taskQueues[queueIndex] <- task:
		return nil
	default:
		return errors.New("task queue is full")
	}
}

func (s *Server) initWorkerPool() {
	workersPerQueue := s.workerCount / s.queueCount
	for i := 0; i < s.queueCount; i++ {
		for j := 0; j < workersPerQueue; j++ {
			ctx, cancel := context.WithCancel(context.Background())
			s.workers[i] = append(s.workers[i], cancel)
			go s.worker(ctx, i)
		}
	}
}

func (s *Server) worker(ctx context.Context, queueIndex int) {
	for {
		select {
		case <-ctx.Done():
			return
		case task, ok := <-s.taskQueues[queueIndex]:
			if !ok {
				return
			}
			task.Handler(task.Args...)
		}
	}
}

func (s *Server) monitor() {
	ticker := time.NewTicker(10 * time.Second) //10秒监测一次
	defer ticker.Stop()

	for range ticker.C {
		s.mutex.Lock()
		for i := 0; i < s.queueCount; i++ {
			queueLen := len(s.taskQueues[i])
			currentWorkers := len(s.workers[i])

			// 任务多的时候加协程
			if queueLen > 100 && currentWorkers < s.maxWorkersPerQueue {
				ctx, cancel := context.WithCancel(context.Background())
				s.workers[i] = append(s.workers[i], cancel)
				go s.worker(ctx, i)
			}

			// 任务少的时候减少协程
			if queueLen < 10 && currentWorkers > s.minWorkersPerQueue {
				lastIndex := len(s.workers[i]) - 1
				s.workers[i][lastIndex]()
				s.workers[i] = s.workers[i][:lastIndex]
			}
		}
		s.mutex.Unlock()
	}
}
