# Сделал: Крылов М А ЭФМО-02-26   
Запуск  
setx APP_PORT 8080

setx APP_PORT 8080

C:\Users\polzovatel>setx JWT_REFRESH_TTL 168h

>setx JWT_TTL 15m

setx JWT_SECRET dev-secret

go run .\cmd\server  

# Практическое занятие №10.
JWT-аутентификация: создание и проверка токенов. Middleware для авторизации

# Примеры curl: 
curl -s -X POST http://localhost:8080/api/v1/login -H "Content-Type: application/json" -d "{\"Email\":\"admin@example.com\",\"Password\":\"secret123\"}"

{"refresh":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6ImFkbWluQGV4YW1wbGUuY29tIiwiZXhwIjoxNzk4NjE5Nzc1LCJpYXQiOjE3OTgwMTQ5NzUsImlzcyI6InB6MTAtYXV0aCIsInJvbGUiOiJhZG1pbiIsInN1YiI6MSwidHlwIjoicmVmcmVzaCJ9.gBWwaKwpGb7XNZAjNXq24UfkvZF6s-6ZvCDKXT3hTz0","token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6ImFkbWluQGV4YW1wbGUuY29tIiwiZXhwIjoxNzk4MDE1ODc1LCJpYXQiOjE3OTgwMTQ5NzUsImlzcyI6InB6MTAtYXV0aCIsInJvbGUiOiJhZG1pbiIsInN1YiI6MSwidHlwIjoiYWNjZXNzIn0._QAxwqlXRR3Q7JUAvMTRYl--yIns3PAH8RlwmMb1s74"}

curl -s http://localhost:8080/api/v1/me -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6ImFkbWluQGV4YW1wbGUuY29tIiwiZXhwIjoxNzk4MDE1ODc1LCJpYXQiOjE3OTgwMTQ5NzUsImlzcyI6InB6MTAtYXV0aCIsInJvbGUiOiJhZG1pbiIsInN1YiI6MSwidHlwIjoiYWNjZXNzIn0._QAxwqlXRR3Q7JUAvMTRYl--yIns3PAH8RlwmMb1s74"

{"email":"admin@example.com","id":1,"role":"admin"}

curl -s http://localhost:8080/api/v1/admin/stats -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6ImFkbWluQGV4YW1wbGUuY29tIiwiZXhwIjoxNzk4MDE1ODc1LCJpYXQiOjE3OTgwMTQ5NzUsImlzcyI6InB6MTAtYXV0aCIsInJvbGUiOiJhZG1pbiIsInN1YiI6MSwidHlwIjoiYWNjZXNzIn0._QAxwqlXRR3Q7JUAvMTRYl--yIns3PAH8RlwmMb1s74"

{"users":2,"version":"1.0"}

curl -s -X POST http://localhost:8080/api/v1/login -H "Content-Type: application/json" -d "{\"Email\":\"user@example.com\",\"Password\":\"secret123\"}"6

{"refresh":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTg2MTk4NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6InJlZnJlc2gifQ.1UbCDPqB1TffCFueK_2No6co_3LLSMb2Xl-pqtam61c","token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTgwMTU5NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6ImFjY2VzcyJ9.QW6CahpAOVGilomsGUIFJORKanEZiVnTtcyHNrTkat8"}

C:\Users\polzovatel>curl -i http://localhost:8080/api/v1/admin/stats -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTgwMTU5NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6ImFjY2VzcyJ9.QW6CahpAOVGilomsGUIFJORKanEZiVnTtcyHNrTkat8"

HTTP/1.1 403 Forbidden
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Wed, 23 Dec 2026 08:42:18 GMT
Content-Length: 10

forbidden

curl -s http://localhost:8080/api/v1/users/1 -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTgwMTU5NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6ImFjY2VzcyJ9.QW6CahpAOVGilomsGUIFJORKanEZiVnTtcyHNrTkat8"

forbidden

curl -s http://localhost:8080/api/v1/users/2 -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTgwMTU5NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6ImFjY2VzcyJ9.QW6CahpAOVGilomsGUIFJORKanEZiVnTtcyHNrTkat8"

{"id":2,"name":"mock-user-2"}

curl -s -X POST http://localhost:8080/api/v1/refresh -H "Content-Type: application/json" -d "{\"Refresh\":\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTgwMTU5NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6ImFjY2VzcyJ9.QW6CahpAOVGilomsGUIFJORKanEZiVnTtcyHNrTkat8\"}"

{"error":"invalid_refresh"}

curl -s -X POST http://localhost:8080/api/v1/refresh -H "Content-Type: application/json" -d "{\"Refresh\":\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTg2MTk4NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6InJlZnJlc2gifQ.1UbCDPqB1TffCFueK_2No6co_3LLSMb2Xl-pqtam61c\"}"

{"refresh":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTg2MjAzMTYsImlhdCI6MTc5ODAxNTUxNiwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6InJlZnJlc2gifQ.5CjKnrQP5SuTR-gX7w69ePlPKJ7HFecVbn7DqmoSYLA","token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTgwMTY0MTYsImlhdCI6MTc5ODAxNTUxNiwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6ImFjY2VzcyJ9.Qf_SkzQvTfAvwSNEpR6YD7y2uwu58nbUkNF_W97Xvhc"}

curl -s -X POST http://localhost:8080/api/v1/refresh -H "Content-Type: application/json" -d "{\"Refresh\":\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJwejEwLWNsaWVudHMiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJleHAiOjE3OTg2MTk4NTksImlhdCI6MTc5ODAxNTA1OSwiaXNzIjoicHoxMC1hdXRoIiwicm9sZSI6InVzZXIiLCJzdWIiOjIsInR5cCI6InJlZnJlc2gifQ.1UbCDPqB1TffCFueK_2No6co_3LLSMb2Xl-pqtam61c\"}"

{"error":"refresh_revoked"}
