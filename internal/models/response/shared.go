package response

type MoWIPData struct {
	MoNumber            string  `json:"MoNumber"`
	PartNo              string  `json:"PartNo"`
	MO_TargetQty        float64 `json:"MO_TargetQty"`
	MO_PassQty          int     `json:"MO_PassQty"`
	MO_NG               int     `json:"MO_NG"`
	MO_Scrap            int     `json:"MO_Scrap"`
	MO_InTime           string  `json:"MO_InTime"`
	LatestLot_InTime    string  `json:"LatestLot_InTime"`
	LatestLot_TargetQty float64 `json:"LatestLot_TargetQty"`
	LatestLot_PassQty   int     `json:"LatestLot_PassQty"`
	LatestLot_NG        int     `json:"LatestLot_NG"`
	LatestLot_Scrap     int     `json:"LatestLot_Scrap"`
	Operator            string  `json:"Operator"`
	Shift               string  `json:"Shift"`
}

type StationEquipment struct {
	EquipmentCode string      `json:"EquipmentCode"`
	EquipmentName string      `json:"EquipmentName"`
	MoWIPDataList []MoWIPData `json:"MoWIPDataList"`
}
