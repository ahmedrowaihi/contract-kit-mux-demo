import Foundation

public enum Asset_Master_Status: String, Codable {
    case ready = "ready"
    case preparing = "preparing"
    case errored = "errored"
}
