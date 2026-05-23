package entity

type meterWaterEntityBase struct {
	UID       string  `json:"uid" db:"uid"`
	MeterNo   string  `json:"meter_no" db:"meter_no"`
	HouseNo   *string `json:"house_no" db:"house_no"`
	OwnerName *string `json:"owner_name,omitempty" db:"owner_name"`
}

type meterWaterBillEntityBase struct {
	UID      string  `json:"uid" db:"uid"`
	BillNo   string  `json:"bill_no" db:"bill_no"`
	NetPrice float64 `json:"net_price" db:"net_price"`
}

type MeterWaterEntity struct {
	meterWaterEntityBase
	Owner ResidentEntityBase `json:"owner,omitempty" db:"owner"`
}

type MeterWaterPagination struct {
	Data       []MeterWaterEntity `json:"data"`
	NextCursor *string            `json:"next_cursor"`
	HasMore    bool               `json:"has_more"`
}

type ReadingHistoryEntity struct {
	UID         string                   `json:"uid" db:"uid"`
	Previous    float64                  `json:"previous" db:"previous"`
	Current     float64                  `json:"current" db:"current"`
	Amount      float64                  `json:"amount" db:"amount"`
	Period      string                   `json:"period" db:"period"`
	ReadingDate string                   `json:"reading_date" db:"reading_date"`
	MeterInfo   meterWaterEntityBase     `json:"meter_info" db:"meter_info"`
	BillInfo    meterWaterBillEntityBase `json:"bill_info" db:"bill_info"`
}

type ReadingHistoryPagination struct {
	Data       []ReadingHistoryEntity `json:"data"`
	NextCursor *string                `json:"next_cursor"`
	HasMore    bool                   `json:"has_more"`
}

type ReadingHistoryPrevNCurrent struct {
	Previous ReadingHistoryEntity  `json:"previous"`
	Current  *ReadingHistoryEntity `json:"current"`
}

type MeterReadingRequestDTO struct {
	MeterId       string  `params:"meter_id" validate:"required,uuid"`
	ReadingAmount float64 `json:"reading_amount" validate:"required"`
}
