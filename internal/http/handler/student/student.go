package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/31jainakshat/studentsApi/internal/storage"
	"github.com/31jainakshat/studentsApi/internal/types"
	"github.com/31jainakshat/studentsApi/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(data storage.Storage) http.HandlerFunc {
	return func(resp http.ResponseWriter, req *http.Request) {

		var student types.Student

		err := json.NewDecoder(req.Body).Decode(&student)
		if errors.Is(err, io.EOF) { // empty body error!
			response.WriteJsonError(resp, http.StatusBadGateway, response.GeneralError(fmt.Errorf("empty body")))
			return
		}
		if err != nil {
			response.WriteJsonError(resp, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// validate request
		if err := validator.New().Struct(student); err != nil {
			errSlice := err.(validator.ValidationErrors)
			response.WriteJsonError(resp, http.StatusBadRequest, response.JsonValidationError(errSlice))
			return // to stop further execution
		}

		lastId, err := data.CreateStudent(
			student.Name, student.Email, student.Age,
		)

		if err != nil {
			response.WriteJsonError(resp, http.StatusInternalServerError, err)
			return
		}

		slog.Info("Student created successfully", slog.String("studentId:", fmt.Sprint(lastId)))
		response.WriteJsonError(resp, http.StatusCreated, map[string]int64{"id": lastId})
	}
}

func RetrieveById(data storage.Storage) http.HandlerFunc {
	return func(resp http.ResponseWriter, req *http.Request) {

		id := req.PathValue("id")
		slog.Info("Retrieving the student with id", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJsonError(resp, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		student, err := data.RetrieveStudentById(intId)

		if err != nil {
			slog.Info("error retrieving student!", slog.String("id", id))
			response.WriteJsonError(resp, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		slog.Info("Student retrieved successfully", slog.String("studentId:", fmt.Sprint(intId)))
		response.WriteJsonError(resp, http.StatusCreated, student)
	}
}

func GetList(data storage.Storage) http.HandlerFunc {
	return func(resp http.ResponseWriter, req *http.Request) {
		slog.Info("retrieving all students...")
		students, err := data.GetStudentList()
		if err != nil {
			response.WriteJsonError(resp, http.StatusInternalServerError, err)
			return
		}
		response.WriteJsonError(resp, http.StatusOK, students)
	}
}

func DeleteStudentById(data storage.Storage) http.HandlerFunc {
	return func(resp http.ResponseWriter, req *http.Request) {
		id := req.PathValue("id")
		slog.Info("deleting the student with ", slog.String("id", id))
		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJsonError(resp, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid id")))
			return
		}
		err = data.DeleteStudent(intId)
		if err != nil {
			response.WriteJsonError(resp, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("no student found")))
			return
		}
		response.WriteJsonError(resp, http.StatusOK, "data deleted successfully")
	}
}

func UpdateStudentById(data storage.Storage) http.HandlerFunc {
    return func(resp http.ResponseWriter, req *http.Request) {
        id := req.PathValue("id")
        slog.Info("updating the student with id", slog.String("id", id))

        intId, err := strconv.ParseInt(id, 10, 64)
        if err != nil {
            response.WriteJsonError(resp, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid id")))
            return
        }
        var student types.Student
        err = json.NewDecoder(req.Body).Decode(&student)
        if errors.Is(err, io.EOF) { // empty body error!
            response.WriteJsonError(resp, http.StatusBadGateway, response.GeneralError(fmt.Errorf("empty body")))
            return
        }
        if err != nil {
            response.WriteJsonError(resp, http.StatusBadRequest, response.GeneralError(err))
            return
        }

        // validate request
        if err := validator.New().Struct(student); err != nil {
            errSlice := err.(validator.ValidationErrors)
            response.WriteJsonError(resp, http.StatusBadRequest, response.JsonValidationError(errSlice))
            return // to stop further execution
        }

        rowsAffected, err := data.UpdateStudent(intId, student.Name, student.Email, student.Age)
        if err != nil {
            response.WriteJsonError(resp, http.StatusInternalServerError, response.GeneralError(err))
            return
        }

        slog.Info("Student updated successfully", slog.String("studentId", id))
        response.WriteJsonError(resp, http.StatusOK, map[string]int64{"rowsAffected": rowsAffected})
    }
}