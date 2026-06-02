package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	dataDir         = "data"
	clientsFile     = "clients.json"
	projectsFile    = "projects.json"
	invoicesFile    = "invoices.json"
)

var validProjectTypes = map[string]bool{
	"插画":   true,
	"设计":   true,
	"动画":   true,
	"其他":   true,
}

type Client struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
}

type Project struct {
	ID         int    `json:"id"`
	ClientName string `json:"client_name"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Amount     int    `json:"amount"`
	Deadline   string `json:"deadline"`
}

type Invoice struct {
	ID        int    `json:"id"`
	ProjectID int    `json:"project_id"`
	Amount    int    `json:"amount"`
	Date      string `json:"date"`
	Note      string `json:"note"`
}

func main() {
	if err := ensureDataDir(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add-client":
		handleAddClient(os.Args[2:])
	case "add-project":
		handleAddProject(os.Args[2:])
	case "invoice":
		handleInvoice(os.Args[2:])
	case "project-detail":
		handleProjectDetail(os.Args[2:])
	case "overdue":
		handleOverdue()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  go run main.go add-client NAME --contact CONTACT --phone PHONE")
	fmt.Println("  go run main.go add-project CLIENT_NAME --name PROJECT_NAME --type TYPE --amount AMOUNT --deadline YYYY-MM-DD")
	fmt.Println("  go run main.go invoice PROJECT_ID --amount AMOUNT --date YYYY-MM-DD --note NOTE")
	fmt.Println("  go run main.go project-detail PROJECT_ID")
	fmt.Println("  go run main.go overdue")
	fmt.Println("\nValid project types: 插画, 设计, 动画, 其他")
}

func ensureDataDir() error {
	return os.MkdirAll(dataDir, 0755)
}

func readJSON(filename string, v interface{}) error {
	path := filepath.Join(dataDir, filename)
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}
	if stat.Size() == 0 {
		return nil
	}

	return json.NewDecoder(file).Decode(v)
}

func writeJSON(filename string, v interface{}) error {
	path := filepath.Join(dataDir, filename)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}

func handleAddClient(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: client name is required")
		fmt.Println("Usage: go run main.go add-client NAME --contact CONTACT --phone PHONE")
		os.Exit(1)
	}

	name := args[0]
	contact := ""
	phone := ""

	fs := flag.NewFlagSet("add-client", flag.ExitOnError)
	fs.StringVar(&contact, "contact", "", "Contact person name")
	fs.StringVar(&phone, "phone", "", "Phone number")
	fs.Parse(args[1:])

	var clients []Client
	if err := readJSON(clientsFile, &clients); err != nil {
		fmt.Printf("Error reading clients: %v\n", err)
		os.Exit(1)
	}

	newID := 1
	if len(clients) > 0 {
		newID = clients[len(clients)-1].ID + 1
	}

	client := Client{
		ID:      newID,
		Name:    name,
		Contact: contact,
		Phone:   phone,
	}

	clients = append(clients, client)
	if err := writeJSON(clientsFile, clients); err != nil {
		fmt.Printf("Error writing clients: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Client added successfully! ID: %d, Name: %s\n", client.ID, client.Name)
}

func handleAddProject(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: client name is required")
		fmt.Println("Usage: go run main.go add-project CLIENT_NAME --name PROJECT_NAME --type TYPE --amount AMOUNT --deadline YYYY-MM-DD")
		os.Exit(1)
	}

	clientName := args[0]
	name := ""
	projectType := ""
	amountStr := ""
	deadline := ""

	fs := flag.NewFlagSet("add-project", flag.ExitOnError)
	fs.StringVar(&name, "name", "", "Project name")
	fs.StringVar(&projectType, "type", "", "Project type (插画/设计/动画/其他)")
	fs.StringVar(&amountStr, "amount", "", "Project amount (in cents, integer)")
	fs.StringVar(&deadline, "deadline", "", "Deadline (YYYY-MM-DD)")
	fs.Parse(args[1:])

	if name == "" {
		fmt.Println("Error: --name is required")
		os.Exit(1)
	}
	if projectType == "" {
		fmt.Println("Error: --type is required")
		os.Exit(1)
	}
	if !validProjectTypes[projectType] {
		fmt.Printf("Error: invalid project type '%s'. Valid types: 插画, 设计, 动画, 其他\n", projectType)
		os.Exit(1)
	}
	if amountStr == "" {
		fmt.Println("Error: --amount is required")
		os.Exit(1)
	}
	amount, err := strconv.Atoi(amountStr)
	if err != nil {
		fmt.Println("Error: --amount must be an integer (in cents)")
		os.Exit(1)
	}
	if amount <= 0 {
		fmt.Println("Error: --amount must be a positive integer (in cents)")
		os.Exit(1)
	}
	if deadline == "" {
		fmt.Println("Error: --deadline is required")
		os.Exit(1)
	}
	if _, err := time.Parse("2006-01-02", deadline); err != nil {
		fmt.Println("Error: --deadline must be in format YYYY-MM-DD")
		os.Exit(1)
	}

	var projects []Project
	if err := readJSON(projectsFile, &projects); err != nil {
		fmt.Printf("Error reading projects: %v\n", err)
		os.Exit(1)
	}

	newID := 1
	if len(projects) > 0 {
		newID = projects[len(projects)-1].ID + 1
	}

	project := Project{
		ID:         newID,
		ClientName: clientName,
		Name:       name,
		Type:       projectType,
		Amount:     amount,
		Deadline:   deadline,
	}

	projects = append(projects, project)
	if err := writeJSON(projectsFile, projects); err != nil {
		fmt.Printf("Error writing projects: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Project added successfully! ID: %d, Name: %s, Amount: %.2f\n", 
		project.ID, project.Name, float64(project.Amount)/100)
}

func handleInvoice(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: project ID is required")
		fmt.Println("Usage: go run main.go invoice PROJECT_ID --amount AMOUNT --date YYYY-MM-DD --note NOTE")
		os.Exit(1)
	}

	projectID, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Error: project ID must be an integer")
		os.Exit(1)
	}

	amountStr := ""
	date := ""
	note := ""

	fs := flag.NewFlagSet("invoice", flag.ExitOnError)
	fs.StringVar(&amountStr, "amount", "", "Invoice amount (in cents)")
	fs.StringVar(&date, "date", "", "Invoice date (YYYY-MM-DD)")
	fs.StringVar(&note, "note", "", "Invoice note")
	fs.Parse(args[1:])

	if amountStr == "" {
		fmt.Println("Error: --amount is required")
		os.Exit(1)
	}
	amount, err := strconv.Atoi(amountStr)
	if err != nil {
		fmt.Println("Error: --amount must be an integer (in cents)")
		os.Exit(1)
	}
	if amount <= 0 {
		fmt.Println("Error: --amount must be a positive integer (in cents)")
		os.Exit(1)
	}
	if date == "" {
		fmt.Println("Error: --date is required")
		os.Exit(1)
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		fmt.Println("Error: --date must be in format YYYY-MM-DD")
		os.Exit(1)
	}

	var projects []Project
	if err := readJSON(projectsFile, &projects); err != nil {
		fmt.Printf("Error reading projects: %v\n", err)
		os.Exit(1)
	}

	var project *Project
	for i := range projects {
		if projects[i].ID == projectID {
			project = &projects[i]
			break
		}
	}
	if project == nil {
		fmt.Printf("Error: project with ID %d not found\n", projectID)
		os.Exit(1)
	}

	var invoices []Invoice
	if err := readJSON(invoicesFile, &invoices); err != nil {
		fmt.Printf("Error reading invoices: %v\n", err)
		os.Exit(1)
	}

	totalInvoiced := 0
	for _, inv := range invoices {
		if inv.ProjectID == projectID {
			totalInvoiced += inv.Amount
		}
	}

	maxAllowed := project.Amount - totalInvoiced
	if totalInvoiced+amount > project.Amount {
		fmt.Printf("Error: invoice amount exceeds project total.\n")
		fmt.Printf("Project total: %.2f\n", float64(project.Amount)/100)
		fmt.Printf("Already invoiced: %.2f\n", float64(totalInvoiced)/100)
		fmt.Printf("This invoice: %.2f\n", float64(amount)/100)
		fmt.Printf("Maximum allowed for this invoice: %.2f\n", float64(maxAllowed)/100)
		os.Exit(1)
	}

	newID := 1
	if len(invoices) > 0 {
		newID = invoices[len(invoices)-1].ID + 1
	}

	invoice := Invoice{
		ID:        newID,
		ProjectID: projectID,
		Amount:    amount,
		Date:      date,
		Note:      note,
	}

	invoices = append(invoices, invoice)
	if err := writeJSON(invoicesFile, invoices); err != nil {
		fmt.Printf("Error writing invoices: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Invoice added successfully! ID: %d, Project ID: %d, Amount: %.2f\n",
		invoice.ID, invoice.ProjectID, float64(invoice.Amount)/100)
}

func handleProjectDetail(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: project ID is required")
		fmt.Println("Usage: go run main.go project-detail PROJECT_ID")
		os.Exit(1)
	}

	projectID, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Error: project ID must be an integer")
		os.Exit(1)
	}

	var projects []Project
	if err := readJSON(projectsFile, &projects); err != nil {
		fmt.Printf("Error reading projects: %v\n", err)
		os.Exit(1)
	}

	var project *Project
	for i := range projects {
		if projects[i].ID == projectID {
			project = &projects[i]
			break
		}
	}
	if project == nil {
		fmt.Printf("Error: project with ID %d not found\n", projectID)
		os.Exit(1)
	}

	var invoices []Invoice
	if err := readJSON(invoicesFile, &invoices); err != nil {
		fmt.Printf("Error reading invoices: %v\n", err)
		os.Exit(1)
	}

	totalInvoiced := 0
	var projectInvoices []Invoice
	for _, inv := range invoices {
		if inv.ProjectID == projectID {
			totalInvoiced += inv.Amount
			projectInvoices = append(projectInvoices, inv)
		}
	}

	remaining := project.Amount - totalInvoiced

	fmt.Println("========================================")
	fmt.Printf("Project ID: %d\n", project.ID)
	fmt.Printf("Project Name: %s\n", project.Name)
	fmt.Printf("Client: %s\n", project.ClientName)
	fmt.Printf("Type: %s\n", project.Type)
	fmt.Printf("Deadline: %s\n", project.Deadline)
	fmt.Println("========================================")
	fmt.Printf("Total Amount:    %10.2f\n", float64(project.Amount)/100)
	fmt.Printf("Invoiced Amount: %10.2f\n", float64(totalInvoiced)/100)
	fmt.Printf("Remaining:       %10.2f\n", float64(remaining)/100)
	fmt.Println("========================================")

	if len(projectInvoices) > 0 {
		fmt.Println("Invoices:")
		for _, inv := range projectInvoices {
			fmt.Printf("  - ID: %d, Date: %s, Amount: %.2f, Note: %s\n",
				inv.ID, inv.Date, float64(inv.Amount)/100, inv.Note)
		}
	}
}

func handleOverdue() {
	var projects []Project
	if err := readJSON(projectsFile, &projects); err != nil {
		fmt.Printf("Error reading projects: %v\n", err)
		os.Exit(1)
	}

	var invoices []Invoice
	if err := readJSON(invoicesFile, &invoices); err != nil {
		fmt.Printf("Error reading invoices: %v\n", err)
		os.Exit(1)
	}

	today := time.Now()
	overdueProjects := []Project{}

	for _, project := range projects {
		deadline, err := time.Parse("2006-01-02", project.Deadline)
		if err != nil {
			continue
		}

		if deadline.After(today) {
			continue
		}

		totalInvoiced := 0
		for _, inv := range invoices {
			if inv.ProjectID == project.ID {
				totalInvoiced += inv.Amount
			}
		}

		if totalInvoiced < project.Amount {
			overdueProjects = append(overdueProjects, project)
		}
	}

	if len(overdueProjects) == 0 {
		fmt.Println("No overdue projects found.")
		return
	}

	fmt.Printf("Found %d overdue project(s):\n\n", len(overdueProjects))
	for _, project := range overdueProjects {
		totalInvoiced := 0
		for _, inv := range invoices {
			if inv.ProjectID == project.ID {
				totalInvoiced += inv.Amount
			}
		}
		remaining := project.Amount - totalInvoiced

		fmt.Println("----------------------------------------")
		fmt.Printf("Project ID: %d\n", project.ID)
		fmt.Printf("Name: %s\n", project.Name)
		fmt.Printf("Client: %s\n", project.ClientName)
		fmt.Printf("Deadline: %s (overdue)\n", project.Deadline)
		fmt.Printf("Total: %.2f, Invoiced: %.2f, Remaining: %.2f\n",
			float64(project.Amount)/100, float64(totalInvoiced)/100, float64(remaining)/100)
	}
	fmt.Println("----------------------------------------")
}
