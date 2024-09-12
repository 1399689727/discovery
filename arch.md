

# 介绍 discovery

1，分析模块
2，告警注册模块
3，日志、通知模块

## 分析模块

1, 生成非java类型的服务；
2, 生成java类型的服务； 
3, 生成服务被监控的唯一端口; PidServicePortMap    (n9ev3)
4, 生成增量的服务端口;      IncPidServicePortMap (prometheus)
5, 生成修复kafka exporter；

## 告警注册模块

### n9ev3

1, 检查agent运行状态
2, 检查本客户端是否注册到tiger的租户
3, n9e端口存活监控
4, 挂载到n9e的分支上

### prometheus

1, 检查agent运行状态
2, 判断 增删改查

3，分为增删改查

- 查：不做事情

- 增：
    包括：
    从dba平台获取tag，（ 绑定kafka-exporter跟kafka instance的关系）
    注册到prometheus，
    更新node信息和服务pid信息

    打印增量情况
    生成服务：端口存活、数据采集
    生成telegraf文件并重启服务

- 删：删telegraf文件，删prometheus注册

- update_force
  删除后增加
