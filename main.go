package main

import (
	"log"
	"pg001/config"
	"pg001/database"
)

func main() {
	//
	cfg, err := config.Load()
	if err != nil {
		//fmt.Println("errors:",err)
		log.Fatalf("读取配置失败%v", err)

	}
	//
	log.Println("读取配置成功")
	//
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("连接失败%v", err)
	}
	log.Println("连接成功")
	err = database.Migrate(db)
	if err != nil {
		log.Fatalf("建表失败%v", err)
	}
	log.Println("建表成功")
	//database.Close(db)
	//log.Println("关闭数据库成功")
}
