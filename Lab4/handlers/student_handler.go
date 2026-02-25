package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"example.com/student-api/models"
	"example.com/student-api/services"
)

type StudentHandler struct {
	Service *services.StudentService
}

func (h *StudentHandler) GetStudents(c *gin.Context) {
	students, err := h.Service.GetStudents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, students)
}

func (h *StudentHandler) GetStudentByID(c *gin.Context) {
	id := c.Param("id")
	student, err := h.Service.GetStudentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}
	c.JSON(http.StatusOK, student)
}

// create student ต้องมือชื่อห้ามค่าว่าง และ GPA ต้องอยู่ระหว่าง 0-4
func (h *StudentHandler) CreateStudent(c *gin.Context) {
	var student models.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.CreateStudent(student); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, student)
}

// update student ต้องเช็คว่ามี student นี้ไหม ถ้าไม่มีให้ return 404 และบังคับใช้ id จาก URL และ validate ชื่อกับ GPA เหมือน create
func (h *StudentHandler) UpdateStudent(c *gin.Context) {
	id := c.Param("id")

	var input models.Student

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// บังคับใช้ id จาก URL
	input.Id = id

	if input.GPA < 0 || input.GPA > 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "GPA must be between 0 and 4"})
		return
	}

	updatedStudent, err := h.Service.UpdateStudent(id, input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	c.JSON(http.StatusOK, updatedStudent)
}

// Delete student ต้องเช็คว่ามี student นี้ไหม ถ้าไม่มีให้ return 404
func (h *StudentHandler) DeleteStudent(c *gin.Context) {
	id := c.Param("id")

	err := h.Service.DeleteStudent(id)
	if err != nil {
		c.JSON(404, gin.H{"error": "Student not found"})
		return
	}

	c.JSON(200, gin.H{"message": "Student deleted successfully"})
}
