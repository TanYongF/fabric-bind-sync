# 基于联盟链的DNS管理与解析系统

此项目作为 Fabric 与 Bind 同步的脚本，通过请求 Fabric 账本，然后将所有的解析记录值写入 root.zone 文件中。再执行 `rndc reload`  重载配置既可完成解析操作。

使用方法可以查看： https://a1q3oflrgly.feishu.cn/docx/Hor8dzbZVoZYSux3eejcz3DOnLh#share-HSy7dXIjzoIVoaxTfJactUb6nzb

## 测试 Zone 文件

![1763715843497-5bs0ej.png](https://kauizhaotan.oss-cn-shanghai.aliyuncs.com/PhotoOmmit/1763715843497-5bs0ej.png)

## 测试命令

测试方法：客户端使用 dig 命令来进行测试

`dig @10.92.2.110 mytest.`

![image-20251121170132381](https://kauizhaotan.oss-cn-shanghai.aliyuncs.com/PhotoOmmit/1763715734957-layzuz.png)


## 编译方法

执行`bash ./build.sh` 即可，然后将编译产物放入 bind 容器中的 /etc/bind/zone 文件夹下面即可。然后按照上述飞书文档开启同步任务。