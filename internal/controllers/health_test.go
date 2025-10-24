package controllers

import (
	"net/http"
	"testing"

	"go.uber.org/mock/gomock"

	"memed/internal/db"
)

type healthTestSetup struct {
	controller *HealthController
	mockDB     *db.MockDBCommonInterface
	ctrl       *gomock.Controller
	testHelper *TestHelper
}

func setupHealthTest(t *testing.T) *healthTestSetup {
	ctrl := gomock.NewController(t)
	mockDB := db.NewMockDBCommonInterface(ctrl)
	controller := NewHealthController(mockDB)
	testHelper := NewTestHelper(t)

	return &healthTestSetup{
		controller: controller,
		mockDB:     mockDB,
		ctrl:       ctrl,
		testHelper: testHelper,
	}
}

func (ts *healthTestSetup) cleanup() {
	ts.ctrl.Finish()
}

func TestHealthController_Index(t *testing.T) {
	t.Run("should return 503 when db is not ready", func(t *testing.T) {
		ts := setupHealthTest(t)
		defer ts.cleanup()

		ts.mockDB.EXPECT().IsDBReady().Return(false)

		req, w := ts.testHelper.CreateRequest("GET", "/health", nil)

		ts.controller.Index(w, req)

		ts.testHelper.AssertResponseStatus(w, http.StatusServiceUnavailable)
	})

	t.Run("should return 200 when db is healthy", func(t *testing.T) {
		ts := setupHealthTest(t)
		defer ts.cleanup()

		ts.mockDB.EXPECT().IsDBReady().Return(true)

		req, w := ts.testHelper.CreateRequest("GET", "/health", nil)

		ts.controller.Index(w, req)

		ts.testHelper.AssertResponseStatus(w, http.StatusOK)
		ts.testHelper.AssertJSONResponse(w, nil)
	})
}
