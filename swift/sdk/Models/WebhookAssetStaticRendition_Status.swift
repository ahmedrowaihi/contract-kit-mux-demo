import Foundation

public enum WebhookAssetStaticRendition_Status: String, Codable {
    case ready = "ready"
    case preparing = "preparing"
    case skipped = "skipped"
    case errored = "errored"
}
