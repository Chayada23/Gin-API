How to run main.go?
If you've already installed go and c++ in your computer.
Open folder in VS code and open terminal.
Commands are Below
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
3. GET /students/{id}
4. PUT /students/{id}
URL Example: http://localhost:8080/students/6609650222
request body example:
{
	"name":"Nani",
	"major":"Computer Science",
	"gpa": 3.8
}
5. DELETE /students/{id}

