import Foundation

public struct UpdateLiveStreamNewAssetSettings: Codable {
    public let mp4Support: UpdateLiveStreamNewAssetSettings_Mp4Support?
    public let masterAccess: UpdateLiveStreamNewAssetSettings_MasterAccess?
    public let videoQuality: UpdateLiveStreamNewAssetSettings_VideoQuality?
    public let meta: AssetMetadata?

    public init(
        mp4Support: UpdateLiveStreamNewAssetSettings_Mp4Support? = nil,
        masterAccess: UpdateLiveStreamNewAssetSettings_MasterAccess? = nil,
        videoQuality: UpdateLiveStreamNewAssetSettings_VideoQuality? = nil,
        meta: AssetMetadata? = nil
    ) {
        self.mp4Support = mp4Support
        self.masterAccess = masterAccess
        self.videoQuality = videoQuality
        self.meta = meta
    }

    enum CodingKeys: String, CodingKey {
        case mp4Support = "mp4_support"
        case masterAccess = "master_access"
        case videoQuality = "video_quality"
        case meta
    }
}
