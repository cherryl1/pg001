package model

import "gorm.io/gorm"

//gorm:index是一个结构体标签
//核心含义是告诉gorm在数据库迁移时
//为这个字段创建一个普通索引,加速基于该字段的查询速度
//在字段上标记gorm:index时,gorm会在建表时自动创建索引
//

//在gorm中标记外键,不是加一个标签这么简单
//它分为关联映射(哪两个表有关联)和物理约束(级联删除/更新)

//用户表 id 用户名
//用户
//账本 债务 资产
//账单
//账本表 id 账单
//账单表 id 名称 消费 日期 类型
//消费表 id
//债务表 id 债务名 金额 日期
//资产表 id 资产名 金额 日期
type User struct {
	gorm.Model
	Name   string
	Abs    []Ab
	Debts  []Debt
	Assets []Asset
}
