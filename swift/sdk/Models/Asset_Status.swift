import Foundation

public enum Asset_Status: String, Codable {
    case preparing = "preparing"
    case ready = "ready"
    case errored = "errored"
}
