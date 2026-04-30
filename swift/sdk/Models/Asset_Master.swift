import Foundation

public struct Asset_Master: Codable {
    public let status: Asset_Master_Status?
    public let url: String?

    public init(
        status: Asset_Master_Status? = nil,
        url: String? = nil
    ) {
        self.status = status
        self.url = url
    }
}
