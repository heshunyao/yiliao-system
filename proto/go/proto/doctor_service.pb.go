// 代码由protoc-gen-go自动生成，请勿手动编辑
// 版本信息:
// 	protoc-gen-go v1.36.11
// 	protoc        v6.30.0--rc2
// 源文件: proto/doctor_service.proto

package proto

import (
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"

	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
)

const (
	// 验证生成的代码是否足够新
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// 验证运行时/protoimpl是否足够新
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

// DoctorInfo 医生信息
type DoctorInfo struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Id             uint32                 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Name           string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	DepartmentName string                 `protobuf:"bytes,3,opt,name=department_name,json=departmentName,proto3" json:"department_name,omitempty"`
	Title          string                 `protobuf:"bytes,4,opt,name=title,proto3" json:"title,omitempty"`
	Specialty      string                 `protobuf:"bytes,5,opt,name=specialty,proto3" json:"specialty,omitempty"`
	Introduction   string                 `protobuf:"bytes,6,opt,name=introduction,proto3" json:"introduction,omitempty"`
	Phone          string                 `protobuf:"bytes,7,opt,name=phone,proto3" json:"phone,omitempty"`
	Email          string                 `protobuf:"bytes,8,opt,name=email,proto3" json:"email,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *DoctorInfo) Reset() {
	*x = DoctorInfo{}
	mi := &file_proto_doctor_service_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DoctorInfo) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DoctorInfo) ProtoMessage() {}

func (x *DoctorInfo) ProtoReflect() protoreflect.Message {
	mi := &file_proto_doctor_service_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use DoctorInfo.ProtoReflect.Descriptor instead.
func (*DoctorInfo) Descriptor() ([]byte, []int) {
	return file_proto_doctor_service_proto_rawDescGZIP(), []int{0}
}

func (x *DoctorInfo) GetId() uint32 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *DoctorInfo) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *DoctorInfo) GetDepartmentName() string {
	if x != nil {
		return x.DepartmentName
	}
	return ""
}

func (x *DoctorInfo) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *DoctorInfo) GetSpecialty() string {
	if x != nil {
		return x.Specialty
	}
	return ""
}

func (x *DoctorInfo) GetIntroduction() string {
	if x != nil {
		return x.Introduction
	}
	return ""
}

func (x *DoctorInfo) GetPhone() string {
	if x != nil {
		return x.Phone
	}
	return ""
}

func (x *DoctorInfo) GetEmail() string {
	if x != nil {
		return x.Email
	}
	return ""
}

// GetDoctorByIDRequest 根据ID获取医生信息请求
type GetDoctorByIDRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	DoctorId      uint32                 `protobuf:"varint,1,opt,name=doctor_id,json=doctorId,proto3" json:"doctor_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetDoctorByIDRequest) Reset() {
	*x = GetDoctorByIDRequest{}
	mi := &file_proto_doctor_service_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetDoctorByIDRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetDoctorByIDRequest) ProtoMessage() {}

func (x *GetDoctorByIDRequest) ProtoReflect() protoreflect.Message {
	mi := &file_proto_doctor_service_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetDoctorByIDRequest.ProtoReflect.Descriptor instead.
func (*GetDoctorByIDRequest) Descriptor() ([]byte, []int) {
	return file_proto_doctor_service_proto_rawDescGZIP(), []int{1}
}

func (x *GetDoctorByIDRequest) GetDoctorId() uint32 {
	if x != nil {
		return x.DoctorId
	}
	return 0
}

// GetDoctorByIDResponse 根据ID获取医生信息响应
type GetDoctorByIDResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Doctor        *DoctorInfo            `protobuf:"bytes,1,opt,name=doctor,proto3" json:"doctor,omitempty"`
	Success       bool                   `protobuf:"varint,2,opt,name=success,proto3" json:"success,omitempty"`
	Error         string                 `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetDoctorByIDResponse) Reset() {
	*x = GetDoctorByIDResponse{}
	mi := &file_proto_doctor_service_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetDoctorByIDResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetDoctorByIDResponse) ProtoMessage() {}

func (x *GetDoctorByIDResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_doctor_service_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetDoctorByIDResponse.ProtoReflect.Descriptor instead.
func (*GetDoctorByIDResponse) Descriptor() ([]byte, []int) {
	return file_proto_doctor_service_proto_rawDescGZIP(), []int{2}
}

func (x *GetDoctorByIDResponse) GetDoctor() *DoctorInfo {
	if x != nil {
		return x.Doctor
	}
	return nil
}

func (x *GetDoctorByIDResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *GetDoctorByIDResponse) GetError() string {
	if x != nil {
		return x.Error
	}
	return ""
}

// GetDoctorsByDepartmentRequest 根据科室获取医生列表请求
type GetDoctorsByDepartmentRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	DepartmentId  uint32                 `protobuf:"varint,1,opt,name=department_id,json=departmentId,proto3" json:"department_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetDoctorsByDepartmentRequest) Reset() {
	*x = GetDoctorsByDepartmentRequest{}
	mi := &file_proto_doctor_service_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetDoctorsByDepartmentRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetDoctorsByDepartmentRequest) ProtoMessage() {}

func (x *GetDoctorsByDepartmentRequest) ProtoReflect() protoreflect.Message {
	mi := &file_proto_doctor_service_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetDoctorsByDepartmentRequest.ProtoReflect.Descriptor instead.
func (*GetDoctorsByDepartmentRequest) Descriptor() ([]byte, []int) {
	return file_proto_doctor_service_proto_rawDescGZIP(), []int{3}
}

func (x *GetDoctorsByDepartmentRequest) GetDepartmentId() uint32 {
	if x != nil {
		return x.DepartmentId
	}
	return 0
}

// GetDoctorsByDepartmentResponse 根据科室获取医生列表响应
type GetDoctorsByDepartmentResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Doctors       []*DoctorInfo          `protobuf:"bytes,1,rep,name=doctors,proto3" json:"doctors,omitempty"`
	Success       bool                   `protobuf:"varint,2,opt,name=success,proto3" json:"success,omitempty"`
	Error         string                 `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetDoctorsByDepartmentResponse) Reset() {
	*x = GetDoctorsByDepartmentResponse{}
	mi := &file_proto_doctor_service_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetDoctorsByDepartmentResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetDoctorsByDepartmentResponse) ProtoMessage() {}

func (x *GetDoctorsByDepartmentResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_doctor_service_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetDoctorsByDepartmentResponse.ProtoReflect.Descriptor instead.
func (*GetDoctorsByDepartmentResponse) Descriptor() ([]byte, []int) {
	return file_proto_doctor_service_proto_rawDescGZIP(), []int{4}
}

func (x *GetDoctorsByDepartmentResponse) GetDoctors() []*DoctorInfo {
	if x != nil {
		return x.Doctors
	}
	return nil
}

func (x *GetDoctorsByDepartmentResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *GetDoctorsByDepartmentResponse) GetError() string {
	if x != nil {
		return x.Error
	}
	return ""
}

var File_proto_doctor_service_proto protoreflect.FileDescriptor

const file_proto_doctor_service_proto_rawDesc = "" +
	"\n" +
	"\x1aproto/doctor_service.proto\x12\x06doctor\"\xdd\x01\n" +
	"\n" +
	"DoctorInfo\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\rR\x02id\x12\x12\n" +
	"\x04name\x18\x02 \x01(\tR\x04name\x12'\n" +
	"\x0fdepartment_name\x18\x03 \x01(\tR\x0edepartmentName\x12\x14\n" +
	"\x05title\x18\x04 \x01(\tR\x05title\x12\x1c\n" +
	"\tspecialty\x18\x05 \x01(\tR\tspecialty\x12\"\n" +
	"\fintroduction\x18\x06 \x01(\tR\fintroduction\x12\x14\n" +
	"\x05phone\x18\a \x01(\tR\x05phone\x12\x14\n" +
	"\x05email\x18\b \x01(\tR\x05email\"3\n" +
	"\x14GetDoctorByIDRequest\x12\x1b\n" +
	"\tdoctor_id\x18\x01 \x01(\rR\bdoctorId\"s\n" +
	"\x15GetDoctorByIDResponse\x12*\n" +
	"\x06doctor\x18\x01 \x01(\v2\x12.doctor.DoctorInfoR\x06doctor\x12\x18\n" +
	"\asuccess\x18\x02 \x01(\bR\asuccess\x12\x14\n" +
	"\x05error\x18\x03 \x01(\tR\x05error\"D\n" +
	"\x1dGetDoctorsByDepartmentRequest\x12#\n" +
	"\rdepartment_id\x18\x01 \x01(\rR\fdepartmentId\"~\n" +
	"\x1eGetDoctorsByDepartmentResponse\x12,\n" +
	"\adoctors\x18\x01 \x03(\v2\x12.doctor.DoctorInfoR\adoctors\x12\x18\n" +
	"\asuccess\x18\x02 \x01(\bR\asuccess\x12\x14\n" +
	"\x05error\x18\x03 \x01(\tR\x05error2\xc6\x01\n" +
	"\rDoctorService\x12L\n" +
	"\rGetDoctorByID\x12\x1c.doctor.GetDoctorByIDRequest\x1a\x1d.doctor.GetDoctorByIDResponse\x12g\n" +
	"\x16GetDoctorsByDepartment\x12%.doctor.GetDoctorsByDepartmentRequest\x1a&.doctor.GetDoctorsByDepartmentResponseB\x1eZ\x1cyiliao_system/proto/go/protob\x06proto3"

var (
	file_proto_doctor_service_proto_rawDescOnce sync.Once
	file_proto_doctor_service_proto_rawDescData []byte
)

func file_proto_doctor_service_proto_rawDescGZIP() []byte {
	file_proto_doctor_service_proto_rawDescOnce.Do(func() {
		file_proto_doctor_service_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_proto_doctor_service_proto_rawDesc), len(file_proto_doctor_service_proto_rawDesc)))
	})
	return file_proto_doctor_service_proto_rawDescData
}

var file_proto_doctor_service_proto_msgTypes = make([]protoimpl.MessageInfo, 5)
var file_proto_doctor_service_proto_goTypes = []any{
	(*DoctorInfo)(nil),                     // 0: doctor.DoctorInfo
	(*GetDoctorByIDRequest)(nil),           // 1: doctor.GetDoctorByIDRequest
	(*GetDoctorByIDResponse)(nil),          // 2: doctor.GetDoctorByIDResponse
	(*GetDoctorsByDepartmentRequest)(nil),  // 3: doctor.GetDoctorsByDepartmentRequest
	(*GetDoctorsByDepartmentResponse)(nil), // 4: doctor.GetDoctorsByDepartmentResponse
}
var file_proto_doctor_service_proto_depIdxs = []int32{
	0, // 0: doctor.GetDoctorByIDResponse.doctor:type_name -> doctor.DoctorInfo
	0, // 1: doctor.GetDoctorsByDepartmentResponse.doctors:type_name -> doctor.DoctorInfo
	1, // 2: doctor.DoctorService.GetDoctorByID:input_type -> doctor.GetDoctorByIDRequest
	3, // 3: doctor.DoctorService.GetDoctorsByDepartment:input_type -> doctor.GetDoctorsByDepartmentRequest
	2, // 4: doctor.DoctorService.GetDoctorByID:output_type -> doctor.GetDoctorByIDResponse
	4, // 5: doctor.DoctorService.GetDoctorsByDepartment:output_type -> doctor.GetDoctorsByDepartmentResponse
	4, // [4:6] is the sub-list for method output_type
	2, // [2:4] is the sub-list for method input_type
	2, // [2:2] is the sub-list for extension type_name
	2, // [2:2] is the sub-list for extension extendee
	0, // [0:2] is the sub-list for field type_name
}

func init() { file_proto_doctor_service_proto_init() }
func file_proto_doctor_service_proto_init() {
	if File_proto_doctor_service_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_proto_doctor_service_proto_rawDesc), len(file_proto_doctor_service_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   5,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_proto_doctor_service_proto_goTypes,
		DependencyIndexes: file_proto_doctor_service_proto_depIdxs,
		MessageInfos:      file_proto_doctor_service_proto_msgTypes,
	}.Build()
	File_proto_doctor_service_proto = out.File
	file_proto_doctor_service_proto_goTypes = nil
	file_proto_doctor_service_proto_depIdxs = nil
}
