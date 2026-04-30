import Foundation

public struct Asset_StaticRenditions: Codable {
    public let status: Asset_StaticRenditions_Status?
    public let files: [StaticRendition]?

    public init(
        status: Asset_StaticRenditions_Status? = nil,
        files: [StaticRendition]? = nil
    ) {
        self.status = status
        self.files = files
    }
}
