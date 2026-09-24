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
		log.Println(err)
	}
	//
	log.Println("读取配置成功")
	//
	db, err := database.New(cfg)
	if err != nil {
		log.Println(err)
	}
	log.Println("连接成功")
	database.Close(db)
	log.Println("关闭数据库成功")
}
