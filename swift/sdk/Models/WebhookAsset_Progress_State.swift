import Foundation

public enum WebhookAsset_Progress_State: String, Codable {
    case ingesting = "ingesting"
    case transcoding = "transcoding"
    case completed = "completed"
    case live = "live"
    case errored = "errored"
}
