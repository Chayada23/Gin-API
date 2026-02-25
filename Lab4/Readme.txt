How to run main.go?
If you've already installed go and c++ in your computer.
Open folder in VS code and open terminal.
-cd Lab4
-go run main.go

Available API 
1. POST /students
request body example:
{
	"id":"6609650222",
	"name":"Chayada",
	"major":"Computer Science",
	"gpa": 3.8
}

2. GET /students
3. GET /students/{student_id}
4. PUT /students/{student_id}
5. DELETE /students/{student_id}
