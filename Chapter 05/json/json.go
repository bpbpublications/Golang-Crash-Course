package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func main() {
	user := User{Name: "Alice", Email: "alice@example.com", Age: 25}
	jsonData, err := json.Marshal(user)
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
	} else {
		fmt.Println(string(jsonData)) // Output: {"name":"Alice","email":"alice@example.com","age":25}
	}

	data := map[string]int{"A": 1, "B": 2}
	jsonDataV1, err := json.Marshal(data)
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
	} else {
		fmt.Println(string(jsonDataV1)) // Output: {"A":1,"B":2}
	}

	userV1 := map[string]interface{}{
		"name":  "Alice",
		"email": "alice@example.com",
		"age":   25,
	}
	jsonDataV2, err := json.MarshalIndent(userV1, "", "  ")
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
	} else {
		fmt.Println(string(jsonDataV2))
	}

	jsonDataV3 := `{"name":"Alice","age":25}`
	var dataV1 map[string]interface{}
	errV1 := json.Unmarshal([]byte(jsonDataV3), &data)
	if errV1 != nil {
		fmt.Println("Error decoding JSON:", errV1)
	} else {
		fmt.Println(dataV1) // Output: map[age:25 name:Alice]
	}

	jsonDataV4 := `{"person":{"name":"Alice","age":25},"status":"active"}`
	var result map[string]interface{}
	errV2 := json.Unmarshal([]byte(jsonDataV4), &result)
	if errV2 != nil {
		fmt.Println("Error decoding JSON:", errV2)
	} else {
		person := result["person"].(map[string]interface{})
		fmt.Println("Name:", person["name"]) // Output: Name: Alice
		fmt.Println("Age:", person["age"])   // Output: Age: 25
	}

	userV2 := UserV1{Name: "Bob", Email: "bob@example.com", IsActive: true}
	jsonDataV5, _ := json.Marshal(userV2)
	fmt.Println(string(jsonDataV5)) // Output: {"name":"Bob","email":"bob@example.com","is_active":true}

	invalidJSON := `{"name":"Alice","age":}`
	var dataV2 map[string]interface{}
	errV3 := json.Unmarshal([]byte(invalidJSON), &dataV2)
	if errV3 != nil {
		fmt.Println("Error decoding JSON:", errV3) // Output: Error decoding JSON: invalid character '}' looking for beginning of value
	}

	userV3 := map[string]string{"name": "Alice", "email": "alice@example.com"}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ") // Pretty printing
	encoder.Encode(userV3)

	jsonStream := `{"name":"Alice","age":25}`
	decoder := json.NewDecoder(strings.NewReader(jsonStream))

	var dataV3 map[string]interface{}
	decoder.Decode(&dataV3)
	fmt.Println(dataV3) // Output: map[name:Alice age:25]

	userV4 := UserV2{Name: "Alice"}
	jsonDataV6, _ := json.Marshal(userV4)
	fmt.Println(string(jsonDataV6)) // Output: {"name":"Alice"}

}

type UserV2 struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

type UserV1 struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	IsActive  bool   `json:"is_active"`
	OmitField string `json:"-"` // This field will not appear in the JSON
}
