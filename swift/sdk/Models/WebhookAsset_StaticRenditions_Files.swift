import Foundation

public struct WebhookAsset_StaticRenditions_Files: Codable {
    public let name: WebhookAsset_StaticRenditions_Files_Name?
    public let ext: WebhookAsset_StaticRenditions_Files_Ext?
    public let height: Int32?
    public let width: Int32?
    public let bitrate: Int64?
    public let filesize: Int64?
    public let type: WebhookAsset_StaticRenditions_Files_Type?
    public let status: WebhookAsset_StaticRenditions_Files_Status?
    public let resolutionTier: WebhookAsset_StaticRenditions_Files_ResolutionTier?
    public let resolution: WebhookAsset_StaticRenditions_Files_Resolution?
    public let id: String?
    public let passthrough: String?

    public init(
        name: WebhookAsset_StaticRenditions_Files_Name? = nil,
        ext: WebhookAsset_StaticRenditions_Files_Ext? = nil,
        height: Int32? = nil,
        width: Int32? = nil,
        bitrate: Int64? = nil,
        filesize: Int64? = nil,
        type: WebhookAsset_StaticRenditions_Files_Type? = nil,
        status: WebhookAsset_StaticRenditions_Files_Status? = nil,
        resolutionTier: WebhookAsset_StaticRenditions_Files_ResolutionTier? = nil,
        resolution: WebhookAsset_StaticRenditions_Files_Resolution? = nil,
        id: String? = nil,
        passthrough: String? = nil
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
    }
}
