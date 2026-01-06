package config

type AppCfg struct {
	Mysql
	Redis
}

type Mysql struct {
	Host     string
	Pose     int
	User     string
	Password string
	Dbname   string
}

type Redis struct {
	Addr     string
	Password string
	DB       int
}
