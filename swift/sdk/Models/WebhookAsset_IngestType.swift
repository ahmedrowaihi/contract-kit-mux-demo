import Foundation

public enum WebhookAsset_IngestType: String, Codable {
    case onDemandUrl = "on_demand_url"
    case onDemandDirectUpload = "on_demand_direct_upload"
    case onDemandClip = "on_demand_clip"
    case liveRtmp = "live_rtmp"
    case liveSrt = "live_srt"
}
