# download service 

## Start development:
- copy repo

```bash
go run cmd/download_service/main.go
```
- curl
- check `./downloads`

## endpoints
- POST /jobs - create a job
- GET /jobs/{job_id} - get status

## description
- pattern - Job Queue/Worker Pool
- Новые задания помещаются в канал chan *job.Job, который выступает в роли очереди задач.
 В роли воркеров - горутины, они обеспечивают паралелльное скачивание 
- При завершении сервис записывает все задачи со статусами queued и downloading в файл /data/jobs_state.json,
при повторном запуске сервиса работа задач возобновляется

