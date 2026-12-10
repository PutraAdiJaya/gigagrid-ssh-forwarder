package config

type PortPreset struct {
	Name        string `json:"name"`
	Port        int    `json:"port"`
	Description string `json:"description"`
}

var PortPresets = []PortPreset{
	{Name: "PostgreSQL", Port: 5432, Description: "PostgreSQL database"},
	{Name: "MySQL/MariaDB", Port: 3306, Description: "MySQL/MariaDB database"},
	{Name: "SQL Server", Port: 1433, Description: "Microsoft SQL Server"},
	{Name: "MongoDB", Port: 27017, Description: "MongoDB database"},
	{Name: "Redis", Port: 6379, Description: "Redis in-memory store"},
	{Name: "Elasticsearch", Port: 9200, Description: "Elasticsearch HTTP"},
	{Name: "RabbitMQ AMQP", Port: 5672, Description: "RabbitMQ AMQP protocol"},
	{Name: "RabbitMQ Mgmt", Port: 15672, Description: "RabbitMQ Management UI"},
	{Name: "Kafka", Port: 9092, Description: "Apache Kafka broker"},
	{Name: "Oracle", Port: 1521, Description: "Oracle database"},
	{Name: "HTTP", Port: 80, Description: "HTTP web server"},
	{Name: "HTTP Alt", Port: 8080, Description: "HTTP alternative port"},
	{Name: "HTTPS", Port: 443, Description: "HTTPS secure web"},
	{Name: "RDP", Port: 3389, Description: "Remote Desktop Protocol"},
	{Name: "SSH", Port: 22, Description: "SSH remote shell"},
	{Name: "VNC", Port: 5900, Description: "VNC remote desktop"},
	{Name: "SMB", Port: 445, Description: "Windows file sharing"},
	{Name: "FTP", Port: 21, Description: "FTP file transfer"},
	{Name: "SMTP", Port: 25, Description: "SMTP mail server"},
	{Name: "LDAP", Port: 389, Description: "LDAP directory"},
}

func GetPortPresets() []PortPreset {
	return PortPresets
}
