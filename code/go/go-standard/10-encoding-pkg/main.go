package main

import (
	"encoding/json"
	"encoding/xml"
	"log"
)

type Person struct {
	UserId   string `xml:"id" json:"id"`
	Username string `xml:"name" json:"name"`
	Age      int    `xml:"age" json:"age"`
	Address  string `xml:"address" json:"address"`
}

type Config struct {
	Database string `yaml:"database"`
	Url      string `yaml:"url"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// -----------------------------------------------     json   --------------------------------------------------------------------------
func jsonMarshal(data any) ([]byte, error) {
	log.Printf("jsonMarshal; %v\n", data)
	return json.Marshal(data)
}

func jsonMarshalIndent(data any) ([]byte, error) {
	log.Printf("jsonMarshalIndent; %v\n", data)
	return json.MarshalIndent(data, "", "\t")
}

func jsonUnmarshal(data []byte, v any) error {
	log.Printf("jsonUnmarshal； %v\n", data)
	return json.Unmarshal(data, v)
}

// -----------------------------------------------     xml   --------------------------------------------------------------------------
func xmlMarshal(data any) ([]byte, error) {
	log.Printf("xmlMarshal; %v\n", data)
	return xml.Marshal(data)
}
func xmlMarshalIndent(data any) ([]byte, error) {
	log.Printf("xmlMarshalIndent; %v\n", data)
	return xml.MarshalIndent(data, "", "\t")
}

func xmlUnmarshal(data []byte, v any) error {
	log.Printf("xmlUnmarshal； %v\n", data)
	return xml.Unmarshal(data, v)
}

func main() {
	person := Person{
		Username: "John",
		Age:      30,
		UserId:   "1",
		Address:  "北京市大兴区",
	}
	// -----------------------------------------------     json   --------------------------------------------------------------------------
	// json Marshal
	jsonSerialData, err := jsonMarshal(person)
	if err != nil {
		log.Println("Error:", err)
		return
	}
	log.Println("json Marshal JSON Data:", string(jsonSerialData))
	// json MarshalIndent
	jsonSerialData, err = jsonMarshalIndent(person)
	if err != nil {
		log.Println("Error:", err)
		return
	}
	log.Println("json jsonMarshalIndent JSON Data:", string(jsonSerialData))
	// json Unmarshal
	var newPerson Person
	err = jsonUnmarshal(jsonSerialData, &newPerson)
	if err != nil {
		log.Println("Error:", err)
		return
	}
	log.Println("Unmarshaled Data:", newPerson)
	// -----------------------------------------------     xml   --------------------------------------------------------------------------
	// xmlMarshal
	xmlSerialData, err := xmlMarshal(person)
	if err != nil {
		log.Println("Error:", err)
		return
	}
	log.Println("xml Marshal XML Data:", string(xmlSerialData))
	// xmlMarshalIndent
	xmlSerialData, err = xmlMarshalIndent(person)
	if err != nil {
		log.Println("Error:", err)
		return
	}
	log.Println("xml MarshalIndent XML Data:", string(xmlSerialData))
	// xmlUnmarshal
	var newPerson2 Person
	err = xmlUnmarshal(xmlSerialData, &newPerson2)
	if err != nil {
		log.Println("Error:", err)
		return
	}
	log.Println("Unmarshaled Data:", newPerson2)
}
