import Foundation

public struct Asset: Codable {
    public let id: String
    public let createdAt: String
    public let status: Asset_Status
    public let duration: Double?
    public let maxStoredResolution: Asset_MaxStoredResolution?
    public let resolutionTier: Asset_ResolutionTier?
    public let maxResolutionTier: Asset_MaxResolutionTier
    public let encodingTier: Asset_EncodingTier
    public let videoQuality: Asset_VideoQuality?
    public let maxStoredFrameRate: Double?
    public let aspectRatio: String?
    public let playbackIds: [PlaybackID]?
    public let tracks: [Track]?
    public let errors: Asset_Errors?
    public let uploadId: String?
    public let isLive: Bool?
    public let passthrough: String?
    public let liveStreamId: String?
    public let master: Asset_Master?
    public let masterAccess: Asset_MasterAccess
    public let mp4Support: Asset_Mp4Support?
    public let sourceAssetId: String?
    public let normalizeAudio: Bool?
    public let staticRenditions: Asset_StaticRenditions?
    public let recordingTimes: [Asset_RecordingTimes]?
    public let nonStandardInputReasons: Asset_NonStandardInputReasons?
    public let test: Bool?
    public let ingestType: Asset_IngestType?
    public let meta: AssetMetadata?
    public let progress: AssetProgress
    public let directives: [AssetDirective]?
    public let generateShots: Bool?
    public let shots: AssetShots?

    public init(
        id: String,
        createdAt: String,
        status: Asset_Status,
        duration: Double? = nil,
        maxStoredResolution: Asset_MaxStoredResolution? = nil,
        resolutionTier: Asset_ResolutionTier? = nil,
        maxResolutionTier: Asset_MaxResolutionTier,
        encodingTier: Asset_EncodingTier,
        videoQuality: Asset_VideoQuality? = nil,
        maxStoredFrameRate: Double? = nil,
        aspectRatio: String? = nil,
        playbackIds: [PlaybackID]? = nil,
        tracks: [Track]? = nil,
        errors: Asset_Errors? = nil,
        uploadId: String? = nil,
        isLive: Bool? = nil,
        passthrough: String? = nil,
        liveStreamId: String? = nil,
        master: Asset_Master? = nil,
        masterAccess: Asset_MasterAccess,
        mp4Support: Asset_Mp4Support? = nil,
        sourceAssetId: String? = nil,
        normalizeAudio: Bool? = nil,
        staticRenditions: Asset_StaticRenditions? = nil,
        recordingTimes: [Asset_RecordingTimes]? = nil,
        nonStandardInputReasons: Asset_NonStandardInputReasons? = nil,
        test: Bool? = nil,
        ingestType: Asset_IngestType? = nil,
        meta: AssetMetadata? = nil,
        progress: AssetProgress,
        directives: [AssetDirective]? = nil,
        generateShots: Bool? = nil,
        shots: AssetShots? = nil
    ) {
        self.id = id
        self.createdAt = createdAt
        self.status = status
        self.duration = duration
        self.maxStoredResolution = maxStoredResolution
        self.resolutionTier = resolutionTier
        self.maxResolutionTier = maxResolutionTier
        self.encodingTier = encodingTier
        self.videoQuality = videoQuality
        self.maxStoredFrameRate = maxStoredFrameRate
        self.aspectRatio = aspectRatio
        self.playbackIds = playbackIds
        self.tracks = tracks
        self.errors = errors
        self.uploadId = uploadId
        self.isLive = isLive
        self.passthrough = passthrough
        self.liveStreamId = liveStreamId
        self.master = master
        self.masterAccess = masterAccess
        self.mp4Support = mp4Support
        self.sourceAssetId = sourceAssetId
        self.normalizeAudio = normalizeAudio
        self.staticRenditions = staticRenditions
        self.recordingTimes = recordingTimes
        self.nonStandardInputReasons = nonStandardInputReasons
        self.test = test
        self.ingestType = ingestType
        self.meta = meta
        self.progress = progress
        self.directives = directives
        self.generateShots = generateShots
        self.shots = shots
    }

    enum CodingKeys: String, CodingKey {
        case id
        case createdAt = "created_at"
        case status
        case duration
        case maxStoredResolution = "max_stored_resolution"
        case resolutionTier = "resolution_tier"
        case maxResolutionTier = "max_resolution_tier"
        case encodingTier = "encoding_tier"
        case videoQuality = "video_quality"
        case maxStoredFrameRate = "max_stored_frame_rate"
        case aspectRatio = "aspect_ratio"
        case playbackIds = "playback_ids"
        case tracks
        case errors
        case uploadId = "upload_id"
        case isLive = "is_live"
        case passthrough
        case liveStreamId = "live_stream_id"
        case master
        case masterAccess = "master_access"
        case mp4Support = "mp4_support"
        case sourceAssetId = "source_asset_id"
        case normalizeAudio = "normalize_audio"
        case staticRenditions = "static_renditions"
        case recordingTimes = "recording_times"
        case nonStandardInputReasons = "non_standard_input_reasons"
        case test
        case ingestType = "ingest_type"
        case meta
        case progress
        case directives
        case generateShots = "generate_shots"
        case shots
    }
}
