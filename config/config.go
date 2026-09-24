package config
//职责：从环境变量或配置文件读取并合成配置
//SQLite是嵌入式数据库
//每个连接直接操作同一个数据库文件
//没有cs架构，所以连接池只是复用文件
//并不会带来像Mysql那样的网络连接复用收益
//写操作是串行的，同一时刻只允许写一个事务
//默认journal模式下，读也会被写阻塞
//内存数据库每个连接都是独立数据库，必须限制为单连接
//SQLite连接池通常有两种策略
//1 SetMaxOpenConns(1) 所有操作串行

//PRAGMA是SQLite特有的配置指令
//类似其他数据库的会话变量或者系统参数
//它适用于查询或修改SQLite的运行行为
//例如
//PRAGMA journal_mode=WAL

//先默认值，再用外部来源覆盖，最后统一校验
import(
	"os"
	"errors"
	"strings"
)
const(
	envDBPath="PG001_DB_PATH"
	defaultDBPath="data/pg.db"
)
type Config struct {
	//端口号
	//sqlite直接读写本地文件
	//没有连接服务器这一步
	//Port string
	//数据库连接定位符
	DBPath string
	MaxOpenConns int

}
//从环境变量或配置文件读取并合成配置
func Load()(Config,error){
	//职责
	//从环境变量或配置文件读取并合成配置
	//////////////////////////////////////
	//填默认值，校验必填项
	//默认值:DB文件路径，端口，连接池参数
	//DSN附加参数
	//////////////////////////////////////
	//PRAGMA
	//SQLite特有的SQL拓展，用来查询或设置数据库
	//例如
	//PRAGMA foreign_keys=ON
	/////////////////////////////////////
	//契约
	//不产生副作用，不连接数据库
	//失败返回错误而并非panic
	/////////////////////////////////////
	//
	var cfg Config
	//SQLite打开的是一个文件
	//MaxOpenConns为1代表串行读取
	cfg.MaxOpenConns=1
	cfg.DBPath=defaultDBPath
	//DBPath有三类合法取值
	//文件路径，特殊名字，URL
	if env,ok:=os.LookupEnv(envDBPath);env!=""&&ok{
		cfg.DBPath=env
		//库代码里的调试输出属于副作用
		//会污染调用方的日志
		//应该删除或改为注入logger
		//fmt.Println("%s",envDBPath)
	}
	if strings.TrimSpace(cfg.DBPath)==""{
		return Config{},errors.New("DBPath不能为空")
	}
	return cfg,nil
}