import Foundation

public struct UpdateAssetRequest: Codable {
    public let passthrough: String?
    public let meta: AssetMetadata?

    public init(
        passthrough: String? = nil,
        meta: AssetMetadata? = nil
    ) {
        self.passthrough = passthrough
        self.meta = meta
    }
}
