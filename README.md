From Project Root
--------------------
1. Up docker using "docker compose up -d" use "docker compose up --build -d" for first time or you update dependencies

if running locally
------------------
2. Run "go run ./worker/main.go" : it will run the worker which will process the queue
3. Run "go run ./api/main.go" : it will execute API server on port 8080
4. Send request to localhost:8080/send-email as post request with email and body param
5. You can see the processing in worker executing tab or at "http://localhost:15672/" using guest/guest user/pass