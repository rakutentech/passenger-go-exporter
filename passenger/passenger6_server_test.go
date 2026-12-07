// Copyright (c) 2020 Rakuten, Inc. All rights reserved.
// Licensed under the MIT License.
// License that can be found in the LICENSE file.

package passenger

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewInstance(t *testing.T) {
	_, passenger, err := createDummyPassengerDir(os.TempDir())
	if err != nil {
		assert.Error(t, err)
	}
	factory := Passenger6ServerFactory{}
	server := factory.NewInstance(passenger)
	assert.Nil(t, server)
}

func TestNewInstanceCheckCreatetionFinalized(t *testing.T) {
	_, passenger, err := createDummyPassengerDir(os.TempDir())
	if err != nil {
		assert.Error(t, err)
	}
	if err := os.Remove(filepath.Join(passenger, "creation_finalized")); err != nil {
		assert.Error(t, err)
	}
	factory := Passenger6ServerFactory{}
	server := factory.NewInstance(passenger)
	assert.Nil(t, server)
}

func TestNewInstanceCheckPasswordFile(t *testing.T) {
	_, passenger, err := createDummyPassengerDir(os.TempDir())
	if err != nil {
		assert.Error(t, err)
	}
	if err := os.Remove(filepath.Join(passenger, "read_only_admin_password.txt")); err != nil {
		assert.Error(t, err)
	}
	factory := Passenger6ServerFactory{}
	server := factory.NewInstance(passenger)
	assert.Nil(t, server)
}

func TestFindInstancesUsePassenger(t *testing.T) {
	if os.Getenv("USE_PASSENGER") != "true" {
		t.Skip("This test should be execute after build only.")
	}

	os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", "/sock")
	defer os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", "")

	factory := &Passenger6ServerFactory{}
	servers := factory.FindInstances()
	assert.NotEmpty(t, servers)

	pool, err := servers[0].Metrics()
	assert.NotNil(t, pool)
	fmt.Printf("%+v", pool)
	assert.Nil(t, err)
}

func TestFindInstancesReturnsAll(t *testing.T) {
	home, err := os.MkdirTemp(os.TempDir(), "go-unit.*")
	if err != nil {
		assert.Error(t, err)
	}
	defer os.RemoveAll(home)

	_, cleanup1 := createDummyPassengerInstance(t, home)
	defer cleanup1()
	_, cleanup2 := createDummyPassengerInstance(t, home)
	defer cleanup2()

	os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", home)
	defer os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", "")

	factory := &Passenger6ServerFactory{}
	servers := factory.FindInstances()
	assert.Len(t, servers, 2)
}

func createDummyPassengerDir(dirname string) (string, string, error) {
	home, err := os.MkdirTemp(dirname, "go-unit.*")
	if err != nil {
		return "", "", err
	}
	passengerHome, err := os.MkdirTemp(home, "passenger.*")
	if err != nil {
		return "", "", err
	}
	err = os.WriteFile(filepath.Join(passengerHome, "creation_finalized"), []byte{}, 0644)
	if err != nil {
		return "", "", err
	}

	err = os.WriteFile(filepath.Join(passengerHome, "read_only_admin_password.txt"), []byte("dummy"), 0644)
	if err != nil {
		return "", "", err
	}
	return home, passengerHome, nil
}

func createDummyPassengerInstance(t *testing.T, dirname string) (string, func()) {
	t.Helper()
	passengerHome, err := os.MkdirTemp(dirname, "passenger.*")
	if err != nil {
		t.Fatalf("mkdir temp failed[%s]", err.Error())
	}
	err = os.WriteFile(filepath.Join(passengerHome, "creation_finalized"), []byte{}, 0644)
	if err != nil {
		t.Fatalf("write file failed[%s]", err.Error())
	}
	err = os.WriteFile(filepath.Join(passengerHome, "read_only_admin_password.txt"), []byte("dummy"), 0644)
	if err != nil {
		t.Fatalf("write file failed[%s]", err.Error())
	}
	cleanupSocket := startFakeAgentSocket(t, passengerHome)
	cleanup := func() {
		cleanupSocket()
		os.RemoveAll(passengerHome)
	}
	return passengerHome, cleanup
}

func startFakeAgentSocket(t *testing.T, passengerHome string) func() {
	t.Helper()
	agentDir := filepath.Join(passengerHome, "agents.s")
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		t.Fatalf("mkdir failed[%s]", err.Error())
	}
	addr := filepath.Join(agentDir, "core_api")
	listener, err := net.Listen("unix", addr)
	if err != nil {
		t.Fatalf("listen failed[%s]", err.Error())
	}
	return func() {
		listener.Close()
		os.Remove(addr)
	}
}

func TestFindInstancesTmpDir(t *testing.T) {
	home, _, err := createDummyPassengerDir(os.TempDir())
	if err != nil {
		assert.Error(t, err)
	}
	os.Setenv("TMPDIR", home)
	defer os.Setenv("TMPDIR", "")

	factory := &Passenger6ServerFactory{}
	servers := factory.FindInstances()
	assert.Empty(t, servers)
}

func TestFindInstancesRegDir(t *testing.T) {
	home, _, err := createDummyPassengerDir(os.TempDir())
	if err != nil {
		assert.Error(t, err)
	}
	os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", home)
	defer os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", "")

	factory := &Passenger6ServerFactory{}
	servers := factory.FindInstances()
	assert.Empty(t, servers)
}

func TestFindInstancesNotFound(t *testing.T) {
	os.Setenv("TMPDIR", os.TempDir())
	defer os.Setenv("TMPDIR", "")

	factory := &Passenger6ServerFactory{}
	servers := factory.FindInstances()
	assert.Empty(t, servers)
}

func TestFindInstancesNotDir(t *testing.T) {
	os.Setenv("TMPDIR", "not-exists")
	defer os.Setenv("TMPDIR", "")

	factory := &Passenger6ServerFactory{}
	servers := factory.FindInstances()
	assert.Empty(t, servers)
}

func TestFindInstancesXMLNotConnect(t *testing.T) {
	home, _, err := createDummyPassengerDir(os.TempDir())
	if err != nil {
		assert.Error(t, err)
	}
	os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", home)
	defer os.Setenv("PASSENGER_INSTANCE_REGISTRY_DIR", "")

	factory := &Passenger6ServerFactory{}
	servers := factory.FindInstances()
	assert.Empty(t, servers) // because of not connect.
}

func TestNewInstanceInstanceID(t *testing.T) {
	_, passengerHome, err := createDummyPassengerDir(os.TempDir())
	if err != nil {
		assert.Error(t, err)
	}
	cleanup := startFakeAgentSocket(t, passengerHome)
	defer cleanup()

	factory := Passenger6ServerFactory{}

	// no properties.json: instance ID is empty.
	server := factory.NewInstance(passengerHome)
	assert.NotNil(t, server)
	assert.Equal(t, "", server.InstanceID())

	// properties.json with name: instance ID is read from it.
	if err := os.WriteFile(filepath.Join(passengerHome, "properties.json"), []byte(`{"name":"my-app"}`), 0644); err != nil {
		assert.Error(t, err)
	}
	server = factory.NewInstance(passengerHome)
	assert.NotNil(t, server)
	assert.Equal(t, "my-app", server.InstanceID())

	// properties.json without name key: instance ID is empty.
	if err := os.WriteFile(filepath.Join(passengerHome, "properties.json"), []byte(`{"other":"value"}`), 0644); err != nil {
		assert.Error(t, err)
	}
	server = factory.NewInstance(passengerHome)
	assert.NotNil(t, server)
	assert.Equal(t, "", server.InstanceID())

	// broken properties.json: instance ID is empty, error is ignored.
	if err := os.WriteFile(filepath.Join(passengerHome, "properties.json"), []byte(`not-json`), 0644); err != nil {
		assert.Error(t, err)
	}
	server = factory.NewInstance(passengerHome)
	assert.NotNil(t, server)
	assert.Equal(t, "", server.InstanceID())
}
