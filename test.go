package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/oAwake/marzban-api-go/marzban"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("failed to load .env", err)
		return
	}
	client, err := marzban.NewClient(&marzban.Config{
		URL:            os.Getenv("MARZBAN_URL"),
		Username:       os.Getenv("MARZBAN_USERNAME"),
		Password:       os.Getenv("MARZBAN_PASSWORD"),
		Proxy:          os.Getenv("MARZBAN_PROXY"),
		LogInputOutPut: false,
	})

	if err != nil {
		log.Fatalf("error occurred while creating client: %v", err)
	}
	log.Println("client created successfully")

	//testGetUser(client)
	//testAddUser(client)
	//testModifyUser(client)
	//testDeleteUser(client)
	testGetUsers(client)
}

func testGetUser(c *marzban.Client) {

	result, err := c.GetUser("awake")
	if err != nil {
		log.Fatalf("\nerror occurred while getting item: %v", err)
	}

	prettyJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("failed to marshal result: %v", err)
	}

	fmt.Printf("\nresult: %s\n", prettyJSON)
}

func testAddUser(c *marzban.Client) {
	user := &marzban.User{
		Username: "awake",
		Proxies: map[marzban.UserProxyType]map[string]any{
			marzban.UserProxyVLESS: {
				"flow": "",
			},
		},
		Inbounds: map[marzban.UserProxyType][]string{
			marzban.UserProxyVLESS: {"VLESSWSNEW"},
		},
		Expire:                 time.Now().Add(30 * 24 * time.Hour).Unix(),
		DataLimit:              1024 * 1024 * 1024,
		DataLimitResetStrategy: marzban.Month,
		Status:                 marzban.Active,
		Note:                   "Test user for API",
		AutoDeleteInDays:       nil,
	}
	id := uuid.New()
	user.SetVMESSProxy(id)
	addedUser, err := c.AddUser(user)
	if err != nil {
		log.Fatalf("\nerror occurred while creating user: %v", err)
	}
	fmt.Printf("\nadded: %+v\n", addedUser)
}

func testModifyUser(c *marzban.Client) {
	user := &marzban.User{
		Username: "awake",
		Proxies: map[marzban.UserProxyType]map[string]any{
			marzban.UserProxyVLESS: {
				"flow": "",
			},
		},
		Inbounds: map[marzban.UserProxyType][]string{
			marzban.UserProxyVLESS: {"VLESSWSNEW"},
		},
		Expire:                 time.Now().Add(30 * 24 * time.Hour).Unix(),
		DataLimit:              1024 * 1024,
		DataLimitResetStrategy: marzban.Month,
		Status:                 marzban.Active,
		Note:                   "Test user for API",
		AutoDeleteInDays:       nil,
	}

	id := uuid.New()
	user.SetVMESSProxy(id)
	addedUser, err := c.UpdateUser(user)
	if err != nil {
		log.Fatalf("\nerror occurred while creating user: %v", err)
	}
	fmt.Printf("\nadded: %+v\n", addedUser)
}

func testDeleteUser(c *marzban.Client) {
	err := c.DeleteUser("awake")
	if err != nil {
		log.Fatalf("\nerror occurred while deleting user: %v", err)
	}
}

func testGetUsers(c *marzban.Client) {
	result, err := c.GetAllUsers(&marzban.UserQueryOptions{Limit: 10})
	if err != nil {
		log.Fatalf("\nerror: %v", err)
	}
	fmt.Printf("\nresult: %+v\n", result)
}
