package commonConstants

// GaugeStaticUserID is the acting user for gauge writes until sessions are
// enabled. The user must exist in `users` (assumption A2 / D16).
const GaugeStaticUserID int64 = 1

// GaugeIDMaxLength is the size of gauge_master.gauge_id.
const GaugeIDMaxLength = 60

// GaugeIDSerialDigits is the zero-padded width of the GaugeMaster ID serial.
const GaugeIDSerialDigits = 4

// GaugeMaster type values (gauge_master.gauge_type).
const (
	GaugeTypeVariable  = "VARIABLE"
	GaugeTypeAttribute = "ATTRIBUTE"
)

// Yes/No values (go_nogo, maintenance_required, newly_purchased).
const (
	GO     = "GO"
	NOGO   = "NO-GO"
	GONOGO = "GO-NOGO"
)
const (
	YES = "YES"
	No  = "NO"
)

// GaugeMaster location values (gauge_master.gauge_location).
const (
	GaugeLocationIncoming   = "Incoming"
	GaugeLocationInProcess  = "In-process"
	GaugeLocationSupplier   = "Supplier"
	GaugeLocationProduction = "Production"
)

// Payment condition values (gauge_master.payment_conditions).
const (
	GaugePaymentAdvance2Months  = "Advanced Payment (2 Months)"
	GaugePaymentAdvance1Month   = "Advanced Payment (1 Month)"
	GaugePaymentPostCalibration = "Post Calibration Payment"
)

// GaugeMaster status values (gauge_master.gauge_status).
const (
	GaugeStatusInUse            = "IN_USE"
	GaugeStatusNotInUse         = "NOT_IN_USE"
	GaugeStatusInStock          = "IN_STOCK"
	GaugeStatusUnderCalibration = "UNDER_CALIBRATION"
	GaugeStatusUnderMaintenance = "UNDER_MAINTENANCE"
)

// Allowed value sets, used for validation. Treat them as read-only.
var (
	GaugeTypes = []string{GaugeTypeVariable, GaugeTypeAttribute}

	GaugeGoNoValues  = []string{GO, NOGO, GONOGO}
	GaugeYesNoValues = []string{YES, No}
	GaugeLocations   = []string{
		GaugeLocationIncoming,
		GaugeLocationInProcess,
		GaugeLocationSupplier,
		GaugeLocationProduction,
	}

	GaugePaymentConditions = []string{
		GaugePaymentAdvance2Months,
		GaugePaymentAdvance1Month,
		GaugePaymentPostCalibration,
	}

	GaugeStatuses = []string{
		GaugeStatusInUse,
		GaugeStatusNotInUse,
		GaugeStatusInStock,
		GaugeStatusUnderCalibration,
		GaugeStatusUnderMaintenance,
	}

	// GaugeCalibrationFrequencies are the allowed calibration frequencies in months.
	GaugeCalibrationFrequencies = []int{3, 6, 12, 18, 24}
)
