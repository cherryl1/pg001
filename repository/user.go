package repository

/*
目的：把每张表的 SQL 细节收敛到独立文件
    向上只暴露类型化的方法，不暴露 *gorm.DB。
方法契约（以 User 为例，其余实体同构）：
- Create(ctx, *User) error
- GetByID(ctx, id uint) (*User, error)
- List(ctx, filter, page, size) ([]User, int64,
error)
    同时返回当页数据与总数
- Update(ctx, id uint, fields map[string]any) error
- Delete(ctx, id uint) error（软删除）
- ExistsBy<业务唯一键>(ctx, value) (bool, error)
必须遵守的规则：所有方法接收 context.Context
    并调用 WithContext；
    错误一律用 %w 包装以保留 errors.Is 判定；
    更新与删除必须显式带条件；
    不返回 *gorm.DB；层内不做业务判断。
*/
import (
	"context"
	"fmt"
	"pg001/model"

	"gorm.io/gorm"
)

type UserRepo interface {
	Create(ctx context.Context, u *model.User) error
	GetByID(ctx context.Context, id uint) (*model.User, error)
	//个人页应该用get，而不是list
	//List()
	Update()
	Delete(ctx context.Context, id uint) error
	ExistsByName(ctx context.Context, name string) (error, bool)
}

// 把用户相关的数据访问逻辑和它依赖的数据库连接
// 等资源，封装到一个对象里，并对外暴露清晰的方法
// 如果用包级函数，调用方每次都要传db，很麻烦
type userRepo struct {
	db *gorm.DB
}

// 构造函数
func NewUserRepo(db *gorm.DB) UserRepo {
	return &userRepo{db: db}
}

// GORM默认生成的数据库列名
// ID	id
// CreatedAt	created_at
// ... 	...
// Name	name
func (r *userRepo) Create(ctx context.Context, u *model.User) error {
	err := gorm.G[model.User](r.db).Create(ctx, u)
	if err != nil {
		return fmt.Errorf("%w创建User失败", err)
	}
	return nil
}
func (r *userRepo) GetByID(ctx context.Context, id uint) (*model.User, error) {
	//withcontext方法为数据库注入上下文
	//将context.Context绑定到数据库操作中
	//允许在数据库查询中传递超时,取消信号
	//以及请求作用域的值
	//在web服务中，如果http请求被客户端超时或取消
	//对应的数据库查询也能被及时终止
	//
	//context.Background方法
	//返回一个空的，根级别的Context
	//永远不会取消，没有超时，没有deadline
	//通常作为其他Context的父节点
	//常见适用于main函数入口
	//初始化程序，测试代码
	//
	//first是GORM的查询方法
	//用于从数据库中检索单条记录
	//err := r.db.WithContext(ctx).First(&u, id).Error
	u, err := gorm.G[model.User](r.db).Where("id=?", id).First(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w得到UserID失败", err)
	}
	return &u, nil
}
func (r *userRepo) Update() {}
func (r *userRepo) Delete(ctx context.Context, id uint) error {
	//delete方法有两个返回值
	//删了几行，err
	_, err := gorm.G[model.User](r.db).Where("id=?", id).Delete(ctx)
	if err != nil {
		return fmt.Errorf("%w删除User失败", err)
	}
	return nil
}

// 按照某个唯一业务键判断目标行是否已存在
// 唯一业务键：
// 看哪个场景下，什么算同一条记录
func (r *userRepo) ExistsByName(ctx context.Context, name string) (error, bool) {
	//GORM中的Count方法用于检索匹配给定查询的记录数
	//使用Count来确定查询中符合特定标准的记录数量
	num, err := gorm.G[model.User](r.db).Where("name=?", name).Count(ctx, "name")
	if err != nil {
		return fmt.Errorf("%w查询存在User名字失败", err), false
	}
	if num > 0 {
		return fmt.Errorf("该User名字存在"), false
	}
	return nil, true
}
