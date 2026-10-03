package database

/*
//Init接收一个config,后返回一个*gorm.DB
//gorm.DB是一个GORM的数据库连接对象
//*表示指针,不直接交给对象本身,而是交给存放的地址
func Init(cfg config.Conifg) *gorm.DB{
	db,err:=gorm.Open(sqlite.Open(cfg.DBPath),&gorm.Config{})
	if err!=nil{
		panic("数据库连接失败:"+err.Error())
	}
	//go的语法允许先执行一条语句,再判断
	//AutoMigrate是GORM的方法,作用是检查数据库表结构
	//并根据传入的模型建表,补充字段返回一个error类型的值
	//nul表示成功,非nil表示失败,失败时打印错误信息并终止程序
	//err:=把AutoMigrate的返回值赋值给新变量err,:=是赋值的简写
	//
	if err:=db.AutoMigrate(
		&model.User{},
		&model.Bill{},
		&model.Ab{},
	);err!=nil{
		panic("数据库表初始化失败:"+err.Error())
	}
	return db
}

*/
/*
实现一个数据库初始化函数，功能是：
1. 读取配置中的数据库文件路径（config.Config 里的 DBPath 字段）
2. 用 SQLite 驱动建立与数据库的连接。
3. 对 model 包中的 User、Bill、Ab 三个模型执行自动建表
（AutoMigrate）。
4. 连接或建表失败时给出明确错误并终止程序；
成功则把数据库连接句柄返回给调用方。
*/
import (
	"fmt"
	"pg001/config"
	"pg001/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func New(cfg config.Config) (*gorm.DB, error) {
	//职责
	//由cfg构造完整DSN(目前不需要)
	//调用gorm.Open(),&gorm.Config{}
	//func Open(driverName,dataSourceName string)
	//(*DB,error)
	db, err := gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("打开数据库文件失败%v", err)
	}
	sqlDB, err := db.DB() //拿到*sql.DB
	//通过DB取得*sql.DB并设置连接池
	//连接池主要提供以下好处
	//提升性能，显著降低请求延迟
	//资源管控，限制最大连接数，防止耗尽资源
	//增强稳定性
	if err != nil {
		return nil, fmt.Errorf("拿到*sql.DB失败%v", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	//执行ping验证连通性
	//*gorm.DB本身没有ping方法，需要拿到底层句柄
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败%v", err)
	}
	//返回句柄
	return db, nil
}

// Migrate与New分开的理由是让连接和建表
// 成为两个可以独立测试，独立调用的步骤
// 测试环境通常只建内存库并迁移，不需要真实文件
func Migrate(db *gorm.DB) error {
	//职责
	//调用db.AutoMigrate(),&model.Bill
	//&model.Ab()
	//把模型结构同步为物理表
	err := db.AutoMigrate(
		&model.Ab{}, &model.User{}, &model.Bill{},
		&model.Debt{}, &model.Asset{},
	)
	if err != nil {
		return fmt.Errorf("建表失败%w", err)
	}
	return nil
}
func Close(db *gorm.DB) error {
	//职责
	//db.DB() 取回 *sql.DB，调用其 Close()
	//gorm层没有关闭方法，必须下沉到databease/sql
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("CLOSE获取数据库对象失败%w", err)
	}
	return sqlDB.Close()
}
