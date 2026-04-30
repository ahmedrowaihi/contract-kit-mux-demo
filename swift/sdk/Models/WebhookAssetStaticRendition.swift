import Foundation

public struct WebhookAssetStaticRendition: Codable {
    public let name: WebhookAssetStaticRendition_Name?
    public let ext: WebhookAssetStaticRendition_Ext?
    public let height: Int32?
    public let width: Int32?
    public let bitrate: Int64?
    public let filesize: String?
    public let type: WebhookAssetStaticRendition_Type?
    public let status: WebhookAssetStaticRendition_Status?
    public let resolutionTier: WebhookAssetStaticRendition_ResolutionTier?
    public let resolution: WebhookAssetStaticRendition_Resolution?
    public let id: String?
    public let passthrough: String?
    public let assetId: String?
    public let error: WebhookAssetStaticRendition_Error?

    public init(
        name: WebhookAssetStaticRendition_Name? = nil,
        ext: WebhookAssetStaticRendition_Ext? = nil,
        height: Int32? = nil,
        width: Int32? = nil,
        bitrate: Int64? = nil,
        filesize: String? = nil,
        type: WebhookAssetStaticRendition_Type? = nil,
        status: WebhookAssetStaticRendition_Status? = nil,
        resolutionTier: WebhookAssetStaticRendition_ResolutionTier? = nil,
        resolution: WebhookAssetStaticRendition_Resolution? = nil,
        id: String? = nil,
        passthrough: String? = nil,
        assetId: String? = nil,
        error: WebhookAssetStaticRendition_Error? = nil
    ) {
        self.name = name
        self.ext = ext
        self.height = height
        self.width = width
        self.bitrate = bitrate
        self.filesize = filesize
        self.type = type
        self.status = status
        self.resolutionTier = resolutionTier
        self.resolution = resolution
        self.id = id
        self.passthrough = passthrough
        self.assetId = assetId
        self.error = error
    }

    enum CodingKeys: String, CodingKey {
        case name
        case ext
        case height
        case width
        case bitrate
        case filesize
        case type
        case status
        case resolutionTier = "resolution_tier"
        case resolution
        case id
        case passthrough
        case assetId = "asset_id"
        case error
    }
}
