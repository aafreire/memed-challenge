package db

import (
	reflect "reflect"

	gomock "go.uber.org/mock/gomock"
)

type MockDBCommonInterface struct {
	ctrl     *gomock.Controller
	recorder *MockDBCommonInterfaceMockRecorder
	isgomock struct{}
}

type MockDBCommonInterfaceMockRecorder struct {
	mock *MockDBCommonInterface
}

func NewMockDBCommonInterface(ctrl *gomock.Controller) *MockDBCommonInterface {
	mock := &MockDBCommonInterface{ctrl: ctrl}
	mock.recorder = &MockDBCommonInterfaceMockRecorder{mock}
	return mock
}

func (m *MockDBCommonInterface) EXPECT() *MockDBCommonInterfaceMockRecorder {
	return m.recorder
}

func (m *MockDBCommonInterface) IsDBReady() bool {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "IsDBReady")
	ret0, _ := ret[0].(bool)
	return ret0
}

func (mr *MockDBCommonInterfaceMockRecorder) IsDBReady() *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "IsDBReady", reflect.TypeOf((*MockDBCommonInterface)(nil).IsDBReady))
}
