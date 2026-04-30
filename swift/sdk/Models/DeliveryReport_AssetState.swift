import Foundation

public enum DeliveryReport_AssetState: String, Codable {
    case ready = "ready"
    case errored = "errored"
    case deleted = "deleted"
}
