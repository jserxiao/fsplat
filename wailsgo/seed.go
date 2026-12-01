package main

// seedData creates sample tables and data for learning SQL
func (a *App) seedData() {
	// ===== 员工表 =====
	a.db.Exec(`CREATE TABLE employees (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		department TEXT,
		salary REAL,
		hire_date TEXT,
		email TEXT
	)`)

	// ===== 部门表 =====
	a.db.Exec(`CREATE TABLE departments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		manager_id INTEGER,
		budget REAL,
		location TEXT
	)`)

	// ===== 订单表 =====
	a.db.Exec(`CREATE TABLE orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		customer_name TEXT NOT NULL,
		product TEXT,
		amount REAL,
		order_date TEXT,
		status TEXT DEFAULT 'pending'
	)`)

	// ===== 学生表 =====
	a.db.Exec(`CREATE TABLE students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		gender TEXT,
		age INTEGER,
		major TEXT,
		enroll_date TEXT
	)`)

	// ===== 课程表 =====
	a.db.Exec(`CREATE TABLE courses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		teacher TEXT,
		credits INTEGER,
		category TEXT
	)`)

	// ===== 选课表（多对多中间表） =====
	a.db.Exec(`CREATE TABLE enrollments (
		student_id INTEGER NOT NULL,
		course_id INTEGER NOT NULL,
		score REAL,
		enroll_date TEXT,
		PRIMARY KEY (student_id, course_id)
	)`)

	// ===== 商品分类表（树形结构） =====
	a.db.Exec(`CREATE TABLE categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		parent_id INTEGER
	)`)

	// ===== 商品表 =====
	a.db.Exec(`CREATE TABLE products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL CHECK(price > 0),
		stock INTEGER DEFAULT 0 CHECK(stock >= 0),
		category_id INTEGER
	)`)

	// ===== 插入部门数据 =====
	a.db.Exec(`INSERT INTO departments (name, manager_id, budget, location) VALUES
		('技术部', 1, 500000, '北京'),
		('市场部', 4, 300000, '上海'),
		('人事部', 7, 200000, '北京'),
		('财务部', 10, 400000, '深圳'),
		('销售部', 13, 600000, '广州')
	`)

	// ===== 插入员工数据 =====
	a.db.Exec(`INSERT INTO employees (name, department, salary, hire_date, email) VALUES
		('张三', '技术部', 15000, '2020-03-15', 'zhangsan@company.com'),
		('李四', '技术部', 18000, '2019-08-20', 'lisi@company.com'),
		('王五', '技术部', 12000, '2021-01-10', 'wangwu@company.com'),
		('赵六', '市场部', 13000, '2020-06-05', 'zhaoliu@company.com'),
		('孙七', '市场部', 11000, '2021-03-22', 'sunqi@company.com'),
		('周八', '市场部', 14000, '2018-11-30', 'zhouba@company.com'),
		('吴九', '人事部', 10000, '2020-09-14', 'wujiu@company.com'),
		('郑十', '人事部', 9000, '2022-02-18', 'zhengshi@company.com'),
		('钱十一', '技术部', 22000, '2017-05-25', 'qian11@company.com'),
		('孙十二', '财务部', 16000, '2019-04-12', 'sun12@company.com'),
		('李十三', '财务部', 15500, '2020-07-08', 'li13@company.com'),
		('王十四', '销售部', 17000, '2018-10-03', 'wang14@company.com'),
		('刘十五', '销售部', 12500, '2021-06-20', 'liu15@company.com'),
		('陈十六', '销售部', 19000, '2017-12-15', 'chen16@company.com'),
		('杨十七', '技术部', 20000, '2016-08-01', 'yang17@company.com')
	`)

	// ===== 插入订单数据 =====
	a.db.Exec(`INSERT INTO orders (customer_name, product, amount, order_date, status) VALUES
		('客户A', '笔记本电脑', 8000, '2024-01-15', 'completed'),
		('客户B', '手机', 3000, '2024-01-20', 'completed'),
		('客户C', '平板电脑', 4000, '2024-02-01', 'pending'),
		('客户A', '耳机', 500, '2024-02-10', 'completed'),
		('客户D', '键盘', 300, '2024-02-15', 'shipped'),
		('客户B', '显示器', 2500, '2024-03-01', 'completed'),
		('客户E', '鼠标', 150, '2024-03-05', 'pending'),
		('客户C', '笔记本电脑', 9000, '2024-03-10', 'shipped'),
		('客户A', '手机', 3500, '2024-03-20', 'completed'),
		('客户F', '平板电脑', 4200, '2024-04-01', 'cancelled')
	`)

	// ===== 插入学生数据 =====
	a.db.Exec(`INSERT INTO students (name, gender, age, major, enroll_date) VALUES
		('张明', '男', 20, '计算机科学', '2023-09-01'),
		('李华', '女', 21, '数学', '2022-09-01'),
		('王芳', '女', 19, '计算机科学', '2024-09-01'),
		('赵伟', '男', 22, '物理', '2021-09-01'),
		('陈静', '女', 20, '数学', '2023-09-01'),
		('刘强', '男', 21, '计算机科学', '2022-09-01'),
		('孙丽', '女', 19, '英语', '2024-09-01'),
		('周杰', '男', 22, '物理', '2021-09-01'),
		('吴敏', '女', 20, '英语', '2023-09-01'),
		('郑浩', '男', 21, '计算机科学', '2022-09-01')
	`)

	// ===== 插入课程数据 =====
	a.db.Exec(`INSERT INTO courses (name, teacher, credits, category) VALUES
		('高等数学', '王教授', 4, '基础'),
		('数据结构', '李教授', 3, '专业核心'),
		('操作系统', '张教授', 3, '专业核心'),
		('大学英语', '刘老师', 2, '基础'),
		('机器学习', '陈教授', 3, '专业选修'),
		('数据库原理', '赵教授', 3, '专业核心'),
		('线性代数', '王教授', 3, '基础'),
		('软件工程', '孙教授', 2, '专业选修')
	`)

	// ===== 插入选课数据 =====
	a.db.Exec(`INSERT INTO enrollments (student_id, course_id, score, enroll_date) VALUES
		(1, 2, 85.5, '2023-09-10'),
		(1, 3, 90.0, '2023-09-10'),
		(1, 6, 88.0, '2023-09-10'),
		(2, 1, 95.0, '2022-09-10'),
		(2, 7, 92.5, '2022-09-10'),
		(3, 2, 78.0, '2024-09-10'),
		(3, 4, 85.0, '2024-09-10'),
		(4, 3, 88.0, '2021-09-10'),
		(4, 5, 91.5, '2021-09-10'),
		(5, 1, 87.0, '2023-09-10'),
		(5, 7, 93.0, '2023-09-10'),
		(6, 2, 82.0, '2022-09-10'),
		(6, 6, 89.5, '2022-09-10'),
		(6, 8, 86.0, '2022-09-10'),
		(7, 4, 90.0, '2024-09-10'),
		(8, 3, 76.0, '2021-09-10'),
		(8, 5, 84.5, '2021-09-10'),
		(9, 4, 88.0, '2023-09-10'),
		(10, 2, 91.0, '2022-09-10'),
		(10, 6, 94.0, '2022-09-10'),
		(10, 8, 87.5, '2022-09-10')
	`)

	// ===== 插入商品分类数据（树形结构） =====
	a.db.Exec(`INSERT INTO categories (name, parent_id) VALUES
		('电子产品', NULL),
		('服装', NULL),
		('食品', NULL),
		('手机', 1),
		('电脑', 1),
		('配件', 1),
		('男装', 2),
		('女装', 2),
		('零食', 3),
		('饮料', 3)
	`)

	// ===== 插入商品数据 =====
	a.db.Exec(`INSERT INTO products (name, price, stock, category_id) VALUES
		('智能手机Pro', 4999.00, 50, 4),
		('平板电脑Air', 2999.00, 30, 4),
		('笔记本电脑Max', 8999.00, 20, 5),
		('台式电脑', 5999.00, 15, 5),
		('无线鼠标', 99.00, 200, 6),
		('机械键盘', 299.00, 100, 6),
		('蓝牙耳机', 399.00, 80, 6),
		('男士T恤', 129.00, 150, 7),
		('男士牛仔裤', 259.00, 80, 7),
		('女士连衣裙', 399.00, 60, 8),
		('女士外套', 599.00, 40, 8),
		('薯片大包', 15.90, 500, 9),
		('巧克力礼盒', 89.00, 120, 9),
		('矿泉水24瓶', 35.00, 300, 10),
		('咖啡拿铁', 12.00, 200, 10)
	`)

	// ===== 创建几个有用的索引 =====
	a.db.Exec(`CREATE INDEX idx_employees_department ON employees(department)`)
	a.db.Exec(`CREATE INDEX idx_employees_salary ON employees(salary)`)
	a.db.Exec(`CREATE INDEX idx_orders_status ON orders(status)`)
	a.db.Exec(`CREATE INDEX idx_enrollments_student ON enrollments(student_id)`)
	a.db.Exec(`CREATE INDEX idx_enrollments_course ON enrollments(course_id)`)
}
