package dao

import "github.com/xionghengheng/ff_plib/db/model"

// DeliveryProgressInterface 双线交付进度节点与操作日志 DAO 接口。
type DeliveryProgressInterface interface {
	GetDeliveryProgressNodesByPackageIDs(packageIDs []string) ([]model.DeliveryProgressNodeModel, error)
	GetDeliveryProgressNode(packageID, nodeKey string) (*model.DeliveryProgressNodeModel, error)
	SaveDeliveryProgressNode(node *model.DeliveryProgressNodeModel) error
	AddDeliveryProgressLog(log *model.DeliveryProgressLogModel) error
	GetDeliveryProgressLogList(packageID string, limit int) ([]model.DeliveryProgressLogModel, error)
}

type DeliveryProgressInterfaceImp struct{}

var ImpDeliveryProgress DeliveryProgressInterface = &DeliveryProgressInterfaceImp{}
