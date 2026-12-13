package dao

import (
	"github.com/jinzhu/gorm"
	"github.com/xionghengheng/ff_plib/db"
	"github.com/xionghengheng/ff_plib/db/model"
)

const (
	deliveryProgressNodeTableName = "delivery_progress_node"
	deliveryProgressLogTableName  = "delivery_progress_log"
	deliveryProgressBatchSize     = 300
	defaultDeliveryLogLimit       = 100
)

func (imp *DeliveryProgressInterfaceImp) GetDeliveryProgressNodesByPackageIDs(packageIDs []string) ([]model.DeliveryProgressNodeModel, error) {
	if len(packageIDs) == 0 {
		return make([]model.DeliveryProgressNodeModel, 0), nil
	}
	result := make([]model.DeliveryProgressNodeModel, 0)
	cli := db.Get()
	for start := 0; start < len(packageIDs); start += deliveryProgressBatchSize {
		end := start + deliveryProgressBatchSize
		if end > len(packageIDs) {
			end = len(packageIDs)
		}
		var batch []model.DeliveryProgressNodeModel
		if err := cli.Table(deliveryProgressNodeTableName).
			Where("package_id IN (?)", packageIDs[start:end]).
			Find(&batch).Error; err != nil {
			return nil, err
		}
		result = append(result, batch...)
	}
	return result, nil
}

func (imp *DeliveryProgressInterfaceImp) GetDeliveryProgressNode(packageID, nodeKey string) (*model.DeliveryProgressNodeModel, error) {
	record := new(model.DeliveryProgressNodeModel)
	err := db.Get().Table(deliveryProgressNodeTableName).
		Where("package_id = ? AND node_key = ?", packageID, nodeKey).
		First(record).Error
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (imp *DeliveryProgressInterfaceImp) SaveDeliveryProgressNode(node *model.DeliveryProgressNodeModel) error {
	cli := db.Get()
	existing := new(model.DeliveryProgressNodeModel)
	err := cli.Table(deliveryProgressNodeTableName).
		Where("package_id = ? AND node_key = ?", node.PackageID, node.NodeKey).
		First(existing).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return cli.Table(deliveryProgressNodeTableName).Create(node).Error
		}
		return err
	}
	node.ID = existing.ID
	updates := map[string]interface{}{
		"uid":             node.UID,
		"is_completed":    node.IsCompleted,
		"manual_override": node.ManualOverride,
		"remark":          node.Remark,
		"completed_by":    node.CompletedBy,
		"completed_ts":    node.CompletedTs,
		"updated_by":      node.UpdatedBy,
		"updated_ts":      node.UpdatedTs,
	}
	return cli.Table(deliveryProgressNodeTableName).
		Model(&model.DeliveryProgressNodeModel{}).
		Where("id = ?", existing.ID).
		Updates(updates).Error
}

func (imp *DeliveryProgressInterfaceImp) AddDeliveryProgressLog(log *model.DeliveryProgressLogModel) error {
	return db.Get().Table(deliveryProgressLogTableName).Create(log).Error
}

func (imp *DeliveryProgressInterfaceImp) GetDeliveryProgressLogList(packageID string, limit int) ([]model.DeliveryProgressLogModel, error) {
	if limit <= 0 {
		limit = defaultDeliveryLogLimit
	}
	var records []model.DeliveryProgressLogModel
	err := db.Get().Table(deliveryProgressLogTableName).
		Where("package_id = ?", packageID).
		Order("created_ts DESC, id DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}
