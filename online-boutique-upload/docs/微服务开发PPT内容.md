================================================================================
    Online Boutique 微服务开发 — PPT 讲解内容
================================================================================

原始系统: 11个微服务(Golang/Java/C#/Python/Node.js)，纯英文，gRPC通信
开发后: 18个微服务，中英双语

--------------------------------------------------------------------------------

1. userservice 用户服务

  做什么: 用户注册、登录、个人信息管理
  怎么实现:
    - Go编写gRPC服务，proto定义Register/Login/GetProfile四个接口
    - 密码用bcrypt哈希存储，登录时比对密文
    - 登录成功生成UUID作为token，通过Cookie写入浏览器
    - SQLite存用户表+token表，单文件零依赖
    - 前端登录/注册页面通过gRPC调用该服务

2. orderhistoryservice 订单历史服务

  做什么: 下单后持久化存储订单，支持查询历史、取消订单
  怎么实现:
    - Go编写，proto定义CreateOrder/ListOrders/CancelOrder接口
    - 订单数据JSON序列化后存入SQLite
    - 分页查询按创建时间倒序，状态管理(PLACED/CANCELLED)
    - 前端"我的订单"页面展示订单列表+状态标签

3. inventoryservice 库存服务

  做什么: 商品库存管理，商品页显示库存，下单时校验/预留/释放
  怎么实现:
    - Go编写，proto定义GetStock/ReserveStock/ReleaseStock
    - SQLite存商品库存，初始9999件，每个商品一条记录
    - 加入购物车时调GetStock检查库存，不足直接跳回商品页提示
    - 下单成功调ReserveStock扣库存，失败调ReleaseStock释放
    - 商品页实时显示"In Stock: XXX available"

4. reviewservice 评论评分服务

  做什么: 用户对商品打分(1-5星)+写文字评论，商品页显示所有评价
  怎么实现:
    - Go编写，proto定义CreateReview/ListReviews/GetAverageRating
    - SQLite存评论表(用户ID/商品ID/评分/内容/时间)
    - 前端实现星级选择器(★/☆ 点击切换+悬停预览)，纯CSS+JS
    - 时间用formatTime函数转为"2006-01-02 15:04"格式

5. notificationservice 通知服务

  做什么: 站内消息推送，下单后自动发通知，用户可查看通知列表
  怎么实现:
    - Go编写，proto定义SendNotification/ListNotifications/MarkAsRead
    - SQLite存通知表，已读/未读状态管理
    - 下单成功后placeOrderHandler自动调用SendNotification
    - 前端"🔔消息通知"页面展示通知列表+已读标记

6. couponservice 优惠券服务

  做什么: 优惠码输入→验证→应用，购物车显示折扣价+划线原价+实付价
  怎么实现:
    - Go编写，proto定义ValidateCoupon/ApplyCoupon/CreateCoupon
    - SQLite预置6个优惠券(百分比折扣/固定减免/免邮三种类型)
    - 验证通过后将优惠码+类型+折扣值存入Cookie
    - viewCartHandler读取Cookie计算折后价传给模板
    - 模板显示: 划线原价(total_cost) + 折扣金额(coupon_discount) + 实付价

7. emailservice-go 邮件服务 (Python→Go重写)

  做什么: 下单后发送HTML订单确认邮件到真实邮箱
  怎么实现:
    - Go重写Python版本的emailservice，proto接口完全兼容
    - 用Go net/smtp包+TLS直连163 SMTP服务器(smtp.163.com:465)
    - SMTP密码存K8s Secret，运行时注入环境变量，非源码明文
    - 邮件内容包含订单号、收货地址、商品清单、物流单号

8. recommendationservice 推荐服务增强

  做什么: 把原来随机推荐改成基于类别的智能推荐
  怎么实现:
    - Python重写ListRecommendations方法
    - 构建"类别→商品"倒排索引
    - 提取用户购物车商品的类别，推荐同类别其他商品
    - 不足5个时按均匀间隔补齐，保证多样性
    - proto接口不变，前端无感知

9. 中文本地化 (i18n)

  做什么: 全站支持中英文切换，不仅是UI文字，商品数据也双语
  怎么实现:
    - Go编写翻译引擎i18n.go，60+键值对的EN/ZH映射表
    - 模板通过{{ T $.lang "key" }}函数调用翻译
    - 商品数据(products.json)新增name_zh/desc_zh/categories_zh字段
    - productcatalogservice通过gRPC metadata读取lang参数返回对应语言
    - header右上角语言切换器，Cookie存储语言偏好
    - 新增自定义SVG商品图片10个，配合双语商品数据

--------------------------------------------------------------------------------
关键技术栈总结

  后端: Go + gRPC + Protobuf + SQLite + bcrypt + SMTP/TLS
  前端: Go html/template + i18n翻译函数 + Cookie状态管理
  部署: Docker多阶段构建(busybox镜像) + K8s(Deployment/Service/Secret)
  数据: 每个服务独立SQLite文件，emptyDir挂载持久化
  安全: K8s Secret管理SMTP密码，bcrypt哈希用户密码
