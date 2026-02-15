package rabbitmq

import (
	"context"
	"log"
	"time"
)

func NewWorkerPool(ctx context.Context, maxWorkers int) *WorkrPool {
	ctx, cancel := context.WithCancel(ctx)
	return &WorkrPool{
		maxWorkers: maxWorkers,
		jobs:       make(chan Job, 100),
		results:    make(chan JobResult, 100),
		ctx:        ctx,
		cancel:     cancel,
	}

}

func (wp *WorkrPool) worker(id int) {
	defer wp.wg.Done()
	log.Printf("Worker %d started", id)

	for {
		select {
		case <-wp.ctx.Done():
			log.Printf("Worker %d stopping", id)
			return
		case job, ok := <-wp.jobs:
			if !ok {
				log.Printf("Worker %d: no more jobs, stopping", id)
				return
			}
			log.Printf("Worker %d processing job: %s", id, job.TaskID)
			result := wp.processJob(&job)
			wp.results <- result
		}
	}
}

func (wp *WorkrPool) processJob(job *Job) JobResult {
	start := time.Now()

	log.Printf("Processing job: %s", job.TaskID)
	time.Sleep(time.Duration(job.ProcessingTimeMs) * time.Millisecond)

	if job.ProcessingTimeMs >= 2000 {
		log.Printf("Job %s failed due to long processing time: %d ms", job.TaskID, job.ProcessingTimeMs)
		return JobResult{
			TaskID:      job.TaskID,
			Status:      "failed",
			ProcessedAt: "",
		}
	}

	elapsed := time.Since(start)
	proc := start.Add(elapsed)

	return JobResult{
		TaskID:      job.TaskID,
		Status:      "processed",
		ProcessedAt: proc.Format(time.RFC3339),
	}
}

func (wp *WorkrPool) Start() {
	for i := 0; i < wp.maxWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}

}

func (wp *WorkrPool) Stop() {
	close(wp.jobs)
	wp.wg.Wait()
	close(wp.results)
	wp.cancel()
}

func (wp *WorkrPool) JobResults() <-chan JobResult {
	return wp.results
}

func (wp *WorkrPool) SubmitJob(job Job) {
	wp.jobs <- job
}
