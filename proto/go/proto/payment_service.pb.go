// 代码由protoc-gen-go自动生成，请勿手动编辑
// 版本信息:
// 	protoc-gen-go v1.36.11
// 	protoc        v6.30.0--rc2
// 源文件: proto/payment_service.proto

package proto

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	// 验证生成的代码是否足够新
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// 验证运行时/protoimpl是否足够新
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

// PaymentRequest 创建支付订单请求
type PaymentRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	PaymentType   string                 `protobuf:"bytes,1,opt,name=payment_type,json=paymentType,proto3" json:"payment_type,omitempty"`
	Amount        float64                `protobuf:"fixed64,2,opt,name=amount,proto3" json:"amount,omitempty"`
	PatientId     uint32                 `protobuf:"varint,3,opt,name=patient_id,json=patientId,proto3" json:"patient_id,omitempty"`
	DoctorId      uint32                 `protobuf:"varint,4,opt,name=doctor_id,json=doctorId,proto3" json:"doctor_id,omitempty"`
	VisitId       uint32                 `protobuf:"varint,5,opt,name=visit_id,json=visitId,proto3" json:"visit_id,omitempty"`
	PaymentMethod string                 `protobuf:"bytes,6,opt,name=payment_method,json=paymentMethod,proto3" json:"payment_method,omitempty"`
	Remark        string                 `protobuf:"bytes,7,opt,name=remark,proto3" json:"remark,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PaymentRequest) Reset() {
	*x = PaymentRequest{}
	mi := &file_proto_payment_service_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PaymentRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PaymentRequest) ProtoMessage() {}

func (x *PaymentRequest) ProtoReflect() protoreflect.Message {
	mi := &file_proto_payment_service_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use PaymentRequest.ProtoReflect.Descriptor instead.
func (*PaymentRequest) Descriptor() ([]byte, []int) {
	return file_proto_payment_service_proto_rawDescGZIP(), []int{0}
}

func (x *PaymentRequest) GetPaymentType() string {
	if x != nil {
		return x.PaymentType
	}
	return ""
}

func (x *PaymentRequest) GetAmount() float64 {
	if x != nil {
		return x.Amount
	}
	return 0
}

func (x *PaymentRequest) GetPatientId() uint32 {
	if x != nil {
		return x.PatientId
	}
	return 0
}

func (x *PaymentRequest) GetDoctorId() uint32 {
	if x != nil {
		return x.DoctorId
	}
	return 0
}

func (x *PaymentRequest) GetVisitId() uint32 {
	if x != nil {
		return x.VisitId
	}
	return 0
}

func (x *PaymentRequest) GetPaymentMethod() string {
	if x != nil {
		return x.PaymentMethod
	}
	return ""
}

func (x *PaymentRequest) GetRemark() string {
	if x != nil {
		return x.Remark
	}
	return ""
}

// PaymentResponse 创建支付订单响应
type PaymentResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	OrderId       string                 `protobuf:"bytes,1,opt,name=order_id,json=orderId,proto3" json:"order_id,omitempty"`
	PayUrl        string                 `protobuf:"bytes,2,opt,name=pay_url,json=payUrl,proto3" json:"pay_url,omitempty"`
	Success       bool                   `protobuf:"varint,3,opt,name=success,proto3" json:"success,omitempty"`
	Error         string                 `protobuf:"bytes,4,opt,name=error,proto3" json:"error,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PaymentResponse) Reset() {
	*x = PaymentResponse{}
	mi := &file_proto_payment_service_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PaymentResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PaymentResponse) ProtoMessage() {}

func (x *PaymentResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_payment_service_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use PaymentResponse.ProtoReflect.Descriptor instead.
func (*PaymentResponse) Descriptor() ([]byte, []int) {
	return file_proto_payment_service_proto_rawDescGZIP(), []int{1}
}

func (x *PaymentResponse) GetOrderId() string {
	if x != nil {
		return x.OrderId
	}
	return ""
}

func (x *PaymentResponse) GetPayUrl() string {
	if x != nil {
		return x.PayUrl
	}
	return ""
}

func (x *PaymentResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *PaymentResponse) GetError() string {
	if x != nil {
		return x.Error
	}
	return ""
}

var File_proto_payment_service_proto protoreflect.FileDescriptor

const file_proto_payment_service_proto_rawDesc = "" +
	"\n" +
	"\x1bproto/payment_service.proto\x12\apayment\"\xe1\x01\n" +
	"\x0ePaymentRequest\x12!\n" +
	"\fpayment_type\x18\x01 \x01(\tR\vpaymentType\x12\x16\n" +
	"\x06amount\x18\x02 \x01(\x01R\x06amount\x12\x1d\n" +
	"\n" +
	"patient_id\x18\x03 \x01(\rR\tpatientId\x12\x1b\n" +
	"\tdoctor_id\x18\x04 \x01(\rR\bdoctorId\x12\x19\n" +
	"\bvisit_id\x18\x05 \x01(\rR\avisitId\x12%\n" +
	"\x0epayment_method\x18\x06 \x01(\tR\rpaymentMethod\x12\x16\n" +
	"\x06remark\x18\a \x01(\tR\x06remark\"u\n" +
	"\x0fPaymentResponse\x12\x19\n" +
	"\border_id\x18\x01 \x01(\tR\aorderId\x12\x17\n" +
	"\apay_url\x18\x02 \x01(\tR\x06payUrl\x12\x18\n" +
	"\asuccess\x18\x03 \x01(\bR\asuccess\x12\x14\n" +
	"\x05error\x18\x04 \x01(\tR\x05error2T\n" +
	"\x0ePaymentService\x12B\n" +
	"\rCreatePayment\x12\x17.payment.PaymentRequest\x1a\x18.payment.PaymentResponseB\x1eZ\x1cyiliao_system/proto/go/protob\x06proto3"

var (
	file_proto_payment_service_proto_rawDescOnce sync.Once
	file_proto_payment_service_proto_rawDescData []byte
)

func file_proto_payment_service_proto_rawDescGZIP() []byte {
	file_proto_payment_service_proto_rawDescOnce.Do(func() {
		file_proto_payment_service_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_proto_payment_service_proto_rawDesc), len(file_proto_payment_service_proto_rawDesc)))
	})
	return file_proto_payment_service_proto_rawDescData
}

var file_proto_payment_service_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_proto_payment_service_proto_goTypes = []any{
	(*PaymentRequest)(nil),  // 0: payment.PaymentRequest
	(*PaymentResponse)(nil), // 1: payment.PaymentResponse
}
var file_proto_payment_service_proto_depIdxs = []int32{
	0, // 0: payment.PaymentService.CreatePayment:input_type -> payment.PaymentRequest
	1, // 1: payment.PaymentService.CreatePayment:output_type -> payment.PaymentResponse
	1, // [1:2] is the sub-list for method output_type
	0, // [0:1] is the sub-list for method input_type
	0, // [0:0] is the sub-list for extension type_name
	0, // [0:0] is the sub-list for extension extendee
	0, // [0:0] is the sub-list for field type_name
}

func init() { file_proto_payment_service_proto_init() }
func file_proto_payment_service_proto_init() {
	if File_proto_payment_service_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_proto_payment_service_proto_rawDesc), len(file_proto_payment_service_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   2,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_proto_payment_service_proto_goTypes,
		DependencyIndexes: file_proto_payment_service_proto_depIdxs,
		MessageInfos:      file_proto_payment_service_proto_msgTypes,
	}.Build()
	File_proto_payment_service_proto = out.File
	file_proto_payment_service_proto_goTypes = nil
	file_proto_payment_service_proto_depIdxs = nil
}
