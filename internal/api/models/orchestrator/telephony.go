package models

type TelephonyIncomingCallStartRequest struct {
    Phone   string `json:"phone"`
    Gateway string `json:"gateway"`
}

type TelephonyIncomingCallStartResponse struct {
    CallID       string `json:"call_id"`
    Scenario     string `json:"scenario"`
    Instructions string `json:"instructions"`
}

type TelephonyIncomingCallFinishRequest struct {
    CallID       string  `json:"call_id"`
    Duration     float64 `json:"duration"`
    ExportS3Path string  `json:"export_s3_path"`
    Dialog       []TelephonyDialogItem `json:"dialog"`
}

type TelephonyDialogItem struct {
    Role string `json:"role"`
    Text string `json:"text"`
    Time string `json:"time"`
}

type TelephonyGiveMeTrunksResponse struct {
    Trunks []TelephonyTrunk `json:"trunks"`
}

type TelephonyTrunk struct {
    Gateway    string `json:"gateway"`
    Username   string `json:"username"`
    Password   string `json:"password"`
    FromUser   string `json:"from_user"`
    FromDomain string `json:"from_domain"`
    Proxy      string `json:"proxy"`
}








