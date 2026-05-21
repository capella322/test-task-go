package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"org-structure-api/internal/domain"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestDepartmentTreeAndCycleValidation(t *testing.T) {
	handler := testHandler(t)

	root := postJSON(t, handler, "/departments/", `{"name":" Engineering "}`, http.StatusCreated)
	rootID := uint(root["id"].(float64))

	backend := postJSON(t, handler, "/departments/", jsonWithParent("Backend", rootID), http.StatusCreated)
	backendID := uint(backend["id"].(float64))

	api := postJSON(t, handler, "/departments/", jsonWithParent("API", backendID), http.StatusCreated)
	apiID := uint(api["id"].(float64))

	postJSON(t, handler, "/departments/"+toString(backendID)+"/employees/", `{"full_name":"Ada Lovelace","position":"Engineer","hired_at":"2025-01-10"}`, http.StatusCreated)

	response := requestJSON(t, handler, http.MethodGet, "/departments/"+toString(rootID)+"?depth=2", nil, http.StatusOK)
	department := response["department"].(map[string]any)
	children := response["children"].([]any)
	require.Len(t, children, 1)
	require.Equal(t, "Engineering", department["name"])

	child := children[0].(map[string]any)
	require.Equal(t, "Backend", child["name"])
	require.Len(t, child["employees"].([]any), 1)
	require.Len(t, child["children"].([]any), 1)

	requestJSON(t, handler, http.MethodPatch, "/departments/"+toString(backendID), bytes.NewBufferString(jsonWithParent("Backend", apiID)), http.StatusConflict)
}

func TestDeleteReassignMovesEmployeesAndKeepsChildren(t *testing.T) {
	handler := testHandler(t)

	source := postJSON(t, handler, "/departments/", `{"name":"Source"}`, http.StatusCreated)
	sourceID := uint(source["id"].(float64))
	target := postJSON(t, handler, "/departments/", `{"name":"Target"}`, http.StatusCreated)
	targetID := uint(target["id"].(float64))
	child := postJSON(t, handler, "/departments/", jsonWithParent("Child", sourceID), http.StatusCreated)
	childID := uint(child["id"].(float64))

	postJSON(t, handler, "/departments/"+toString(sourceID)+"/employees/", `{"full_name":"Grace Hopper","position":"Manager"}`, http.StatusCreated)

	req := httptest.NewRequest(http.MethodDelete, "/departments/"+toString(sourceID)+"?mode=reassign&reassign_to_department_id="+toString(targetID), nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusNoContent, rec.Code)

	targetResponse := requestJSON(t, handler, http.MethodGet, "/departments/"+toString(targetID), nil, http.StatusOK)
	require.Len(t, targetResponse["employees"].([]any), 1)

	childResponse := requestJSON(t, handler, http.MethodGet, "/departments/"+toString(childID), nil, http.StatusOK)
	childDepartment := childResponse["department"].(map[string]any)
	require.Nil(t, childDepartment["parent_id"])
}

func testHandler(t *testing.T) http.Handler {
	t.Helper()

	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared&_foreign_keys=on"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.Department{}, &domain.Employee{}))
	require.NoError(t, db.Exec("CREATE UNIQUE INDEX departments_unique_root_name ON departments (name) WHERE parent_id IS NULL").Error)
	require.NoError(t, db.Exec("CREATE UNIQUE INDEX departments_unique_parent_name ON departments (parent_id, name) WHERE parent_id IS NOT NULL").Error)

	return NewHandler(db).Routes()
}

func postJSON(t *testing.T, handler http.Handler, path string, body string, status int) map[string]any {
	t.Helper()
	return requestJSON(t, handler, http.MethodPost, path, bytes.NewBufferString(body), status)
}

func requestJSON(t *testing.T, handler http.Handler, method string, path string, body *bytes.Buffer, status int) map[string]any {
	t.Helper()

	var reader *bytes.Buffer
	if body == nil {
		reader = bytes.NewBuffer(nil)
	} else {
		reader = body
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	require.Equal(t, status, rec.Code, rec.Body.String())
	if rec.Body.Len() == 0 {
		return map[string]any{}
	}

	var response map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	return response
}

func jsonWithParent(name string, parentID uint) string {
	return `{"name":"` + name + `","parent_id":` + toString(parentID) + `}`
}

func toString(value uint) string {
	return strconv.FormatUint(uint64(value), 10)
}
