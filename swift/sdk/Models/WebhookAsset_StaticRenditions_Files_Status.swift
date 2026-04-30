import Foundation

public enum WebhookAsset_StaticRenditions_Files_Status: String, Codable {
    case ready = "ready"
    case preparing = "preparing"
    case skipped = "skipped"
    case errored = "errored"
}
