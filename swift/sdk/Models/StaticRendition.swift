import Foundation

public struct StaticRendition: Codable {
    public let name: StaticRendition_Name?
    public let ext: StaticRendition_Ext?
    public let height: Int32?
    public let width: Int32?
    public let bitrate: Int64?
    public let filesize: String?
    public let type: StaticRendition_Type?
    public let status: StaticRendition_Status?
    public let resolutionTier: StaticRendition_ResolutionTier?
    public let resolution: StaticRendition_Resolution?
    public let id: String?
    public let passthrough: String?

    public init(
        name: StaticRendition_Name? = nil,
        ext: StaticRendition_Ext? = nil,
        height: Int32? = nil,
        width: Int32? = nil,
        bitrate: Int64? = nil,
        filesize: String? = nil,
        type: StaticRendition_Type? = nil,
        status: StaticRendition_Status? = nil,
        resolutionTier: StaticRendition_ResolutionTier? = nil,
        resolution: StaticRendition_Resolution? = nil,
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
