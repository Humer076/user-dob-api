// Package docs contains the Swagger/OpenAPI document used by Swagger UI.
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "schemes": {{ marshal .Schemes }},
  "swagger": "2.0",
  "info": {
    "description": "{{escape .Description}}",
    "title": "{{.Title}}",
    "version": "{{.Version}}"
  },
  "host": "{{.Host}}",
  "basePath": "{{.BasePath}}",
  "paths": {
    "/users": {
      "post": {
        "description": "Create a user with name and date of birth.",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "tags": ["users"],
        "summary": "Create user",
        "parameters": [
          {
            "description": "User data",
            "name": "user",
            "in": "body",
            "required": true,
            "schema": { "$ref": "#/definitions/models.UserRequest" }
          }
        ],
        "responses": {
          "201": {
            "description": "Created",
            "schema": { "$ref": "#/definitions/models.UserResponse" }
          },
          "400": {
            "description": "Bad Request",
            "schema": { "$ref": "#/definitions/models.ErrorResponse" }
          }
        }
      },
      "get": {
        "description": "Get all users. Age is calculated dynamically.",
        "produces": ["application/json"],
        "tags": ["users"],
        "summary": "List users",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "type": "array",
              "items": { "$ref": "#/definitions/models.UserWithAgeResponse" }
            }
          }
        }
      }
    },
    "/users/{id}": {
      "get": {
        "description": "Get one user by id. Age is calculated dynamically.",
        "produces": ["application/json"],
        "tags": ["users"],
        "summary": "Get user by id",
        "parameters": [
          {
            "type": "integer",
            "description": "User ID",
            "name": "id",
            "in": "path",
            "required": true
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "schema": { "$ref": "#/definitions/models.UserWithAgeResponse" }
          },
          "404": {
            "description": "Not Found",
            "schema": { "$ref": "#/definitions/models.ErrorResponse" }
          }
        }
      },
      "put": {
        "description": "Update user name and date of birth.",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "tags": ["users"],
        "summary": "Update user",
        "parameters": [
          {
            "type": "integer",
            "description": "User ID",
            "name": "id",
            "in": "path",
            "required": true
          },
          {
            "description": "Updated user data",
            "name": "user",
            "in": "body",
            "required": true,
            "schema": { "$ref": "#/definitions/models.UserRequest" }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "schema": { "$ref": "#/definitions/models.UserResponse" }
          },
          "400": {
            "description": "Bad Request",
            "schema": { "$ref": "#/definitions/models.ErrorResponse" }
          },
          "404": {
            "description": "Not Found",
            "schema": { "$ref": "#/definitions/models.ErrorResponse" }
          }
        }
      },
      "delete": {
        "description": "Delete user by id.",
        "tags": ["users"],
        "summary": "Delete user",
        "parameters": [
          {
            "type": "integer",
            "description": "User ID",
            "name": "id",
            "in": "path",
            "required": true
          }
        ],
        "responses": {
          "204": { "description": "No Content" },
          "404": {
            "description": "Not Found",
            "schema": { "$ref": "#/definitions/models.ErrorResponse" }
          }
        }
      }
    }
  },
  "definitions": {
    "models.ErrorResponse": {
      "type": "object",
      "properties": {
        "error": { "type": "string", "example": "user not found" }
      }
    },
    "models.UserRequest": {
      "type": "object",
      "required": ["name", "dob"],
      "properties": {
        "name": { "type": "string", "example": "Alice" },
        "dob": { "type": "string", "example": "1990-05-10" }
      }
    },
    "models.UserResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "integer", "example": 1 },
        "name": { "type": "string", "example": "Alice" },
        "dob": { "type": "string", "example": "1990-05-10" }
      }
    },
    "models.UserWithAgeResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "integer", "example": 1 },
        "name": { "type": "string", "example": "Alice" },
        "dob": { "type": "string", "example": "1990-05-10" },
        "age": { "type": "integer", "example": 35 }
      }
    }
  }
}`

var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "localhost:8080",
	BasePath:         "/",
	Schemes:          []string{"http"},
	Title:            "User DOB API",
	Description:      "Simple GoFiber API to manage users with DOB and calculated age.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
