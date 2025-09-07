# For server code
docker build -t vsock-server:1.0  .  

 docker save vsock-server:1.0 -o vsock-server.tar

 scp ./vsock-server.tar root@101.37.161.29:/root/


# on the cloud ecs

安装docker


安装enclave CLI[https://help.aliyun.com/zh/ecs/user-guide/build-a-confidential-computing-environment-by-using-enclave?spm=a2c4g.11186623.help-menu-25365.d_4_1_9_2_4.2da52a9c04oCB7&scm=20140722.H_203433._.OR_help-T_cn~zh-V_1]

docker load -i ./vsock-server.tar

sudo enclave-cli build-enclave --docker-uri vsock-server:1.0 --output-file vsock-server.eif

sudo enclave-cli run-enclave --cpu-count 2 --memory 1024 --eif-path  vsock-server.eif --debug-mode

# client  

编译后直接运行 

./client 

 

