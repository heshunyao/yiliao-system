// 代码由protoc-gen-go-grpc自动生成，请勿手动编辑
// 版本信息:
// - protoc-gen-go-grpc v1.6.1
// - protoc             v6.30.0--rc2
// 源文件: proto/doctor_service.proto

package proto

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// 这是一个编译时断言，确保生成的文件
// 与编译时使用的grpc包兼容
// 需要gRPC-Go v1.64.0或更高版本
const _ = grpc.SupportPackageIsVersion9

const (
	DoctorService_GetDoctorByID_FullMethodName          = "/doctor.DoctorService/GetDoctorByID"
	DoctorService_GetDoctorsByDepartment_FullMethodName = "/doctor.DoctorService/GetDoctorsByDepartment"
)

// DoctorServiceClient是DoctorService服务的客户端API
//
// 关于ctx的使用和关闭/结束流式RPC的语义，请参考 https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream
//
// DoctorService 医生服务接口
type DoctorServiceClient interface {
	// GetDoctorByID 根据ID获取医生信息
	GetDoctorByID(ctx context.Context, in *GetDoctorByIDRequest, opts ...grpc.CallOption) (*GetDoctorByIDResponse, error)
	// GetDoctorsByDepartment 根据科室获取医生列表
	GetDoctorsByDepartment(ctx context.Context, in *GetDoctorsByDepartmentRequest, opts ...grpc.CallOption) (*GetDoctorsByDepartmentResponse, error)
}

type doctorServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewDoctorServiceClient(cc grpc.ClientConnInterface) DoctorServiceClient {
	return &doctorServiceClient{cc}
}

func (c *doctorServiceClient) GetDoctorByID(ctx context.Context, in *GetDoctorByIDRequest, opts ...grpc.CallOption) (*GetDoctorByIDResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetDoctorByIDResponse)
	err := c.cc.Invoke(ctx, DoctorService_GetDoctorByID_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *doctorServiceClient) GetDoctorsByDepartment(ctx context.Context, in *GetDoctorsByDepartmentRequest, opts ...grpc.CallOption) (*GetDoctorsByDepartmentResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetDoctorsByDepartmentResponse)
	err := c.cc.Invoke(ctx, DoctorService_GetDoctorsByDepartment_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DoctorServiceServer is the server API for DoctorService service.
// All implementations must embed UnimplementedDoctorServiceServer
// for forward compatibility.
//
// DoctorService 医生服务接口
type DoctorServiceServer interface {
	// GetDoctorByID 根据ID获取医生信息
	GetDoctorByID(context.Context, *GetDoctorByIDRequest) (*GetDoctorByIDResponse, error)
	// GetDoctorsByDepartment 根据科室获取医生列表
	GetDoctorsByDepartment(context.Context, *GetDoctorsByDepartmentRequest) (*GetDoctorsByDepartmentResponse, error)
	mustEmbedUnimplementedDoctorServiceServer()
}

// UnimplementedDoctorServiceServer must be embedded to have
// forward compatible implementations.
//
// NOTE: this should be embedded by value instead of pointer to avoid a nil
// pointer dereference when methods are called.
type UnimplementedDoctorServiceServer struct{}

func (UnimplementedDoctorServiceServer) GetDoctorByID(context.Context, *GetDoctorByIDRequest) (*GetDoctorByIDResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetDoctorByID not implemented")
}
func (UnimplementedDoctorServiceServer) GetDoctorsByDepartment(context.Context, *GetDoctorsByDepartmentRequest) (*GetDoctorsByDepartmentResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetDoctorsByDepartment not implemented")
}
func (UnimplementedDoctorServiceServer) mustEmbedUnimplementedDoctorServiceServer() {}
func (UnimplementedDoctorServiceServer) testEmbeddedByValue()                       {}

// UnsafeDoctorServiceServer may be embedded to opt out of forward compatibility for this service.
// Use of this interface is not recommended, as added methods to DoctorServiceServer will
// result in compilation errors.
type UnsafeDoctorServiceServer interface {
	mustEmbedUnimplementedDoctorServiceServer()
}

func RegisterDoctorServiceServer(s grpc.ServiceRegistrar, srv DoctorServiceServer) {
	// If the following call panics, it indicates UnimplementedDoctorServiceServer was
	// embedded by pointer and is nil.  This will cause panics if an
	// unimplemented method is ever invoked, so we test this at initialization
	// time to prevent it from happening at runtime later due to I/O.
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&DoctorService_ServiceDesc, srv)
}

func _DoctorService_GetDoctorByID_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetDoctorByIDRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DoctorServiceServer).GetDoctorByID(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: DoctorService_GetDoctorByID_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DoctorServiceServer).GetDoctorByID(ctx, req.(*GetDoctorByIDRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _DoctorService_GetDoctorsByDepartment_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetDoctorsByDepartmentRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DoctorServiceServer).GetDoctorsByDepartment(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: DoctorService_GetDoctorsByDepartment_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DoctorServiceServer).GetDoctorsByDepartment(ctx, req.(*GetDoctorsByDepartmentRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// DoctorService_ServiceDesc is the grpc.ServiceDesc for DoctorService service.
// It's only intended for direct use with grpc.RegisterService,
// and not to be introspected or modified (even as a copy)
var DoctorService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "doctor.DoctorService",
	HandlerType: (*DoctorServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetDoctorByID",
			Handler:    _DoctorService_GetDoctorByID_Handler,
		},
		{
			MethodName: "GetDoctorsByDepartment",
			Handler:    _DoctorService_GetDoctorsByDepartment_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/doctor_service.proto",
}
