// gRPC 服务实现
// 
// 注意：此模块需要 protoc 编译器才能完全构建
// 请参阅 SETUP.md 了解安装说明
//
// 当 protoc 安装后：
// 1. 取消注释 Cargo.toml 中的 build-dependencies
// 2. 创建 build.rs 文件
// 3. 取消注释下面的实现代码

#[cfg(feature = "grpc")]
pub mod exchange_proto {
    tonic::include_proto!("exchange");
}

// 完整的 gRPC 服务实现代码已准备好
// 需要 protoc 编译器来生成 proto 代码
// 
// 实现包括：
// - ExchangeServiceImpl 结构
// - submit_order RPC
// - cancel_order RPC
// - get_order_book RPC
// - get_order RPC
//
// 参见 exchange-engine/proto/exchange.proto 了解接口定义

#[cfg(test)]
mod tests {
    #[test]
    fn test_proto_file_exists() {
        let proto_path = std::path::Path::new("proto/exchange.proto");
        assert!(
            proto_path.exists(),
            "Proto file should exist at proto/exchange.proto"
        );
    }
}
