# Load Balancer & Reverse Proxy на Go

Учебный практический проект для закрепления ключевых концепций веб-разработки и параллелизма в Go:
* `net/http` и `net/http/httputil` (Reverse Proxy)
* Алгоритмы балансировки нагрузки (Round-Robin)
* Потокобезопасность (`sync.RWMutex`, `sync/atomic`)
* Фоновые проверки состояния (Health Checks) через горутины и `time.Ticker`
* Ограничение частоты запросов (Rate Limiting) по алгоритму Token Bucket
* Обработка сигналов ОС и Graceful Shutdown

База знаний и проектный план: [go-load-balancer (Reverse Proxy).md](file:///home/aleksandr/Documents/MyBase/10%20Projects/go-load-balancer%20(Reverse%20Proxy).md).
