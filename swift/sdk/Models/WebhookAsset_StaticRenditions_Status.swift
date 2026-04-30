import Foundation

public enum WebhookAsset_StaticRenditions_Status: String, Codable {
    case ready = "ready"
    case preparing = "preparing"
    case disabled = "disabled"
    case errored = "errored"
}
