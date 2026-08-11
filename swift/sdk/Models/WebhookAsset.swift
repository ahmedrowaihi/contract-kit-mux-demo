import Foundation

public struct WebhookAsset: Codable {
    public let id: String
    public let createdAt: Int32
    public let status: WebhookAsset_Status
    public let duration: Double?
    public let maxStoredResolution: WebhookAsset_MaxStoredResolution?
    public let resolutionTier: WebhookAsset_ResolutionTier?
    public let maxResolutionTier: WebhookAsset_MaxResolutionTier
    public let encodingTier: WebhookAsset_EncodingTier
    public let videoQuality: WebhookAsset_VideoQuality?
    public let maxStoredFrameRate: Double?
    public let aspectRatio: String?
    public let playbackIds: [WebhookAsset_PlaybackIds]?
    public let tracks: [WebhookAsset_Tracks]?
    public let errors: WebhookAsset_Errors?
    public let uploadId: String?
    public let isLive: Bool?
    public let passthrough: String?
    public let liveStreamId: String?
    public let master: WebhookAsset_Master?
    public let masterAccess: WebhookAsset_MasterAccess
    public let mp4Support: WebhookAsset_Mp4Support?
    public let sourceAssetId: String?
    public let normalizeAudio: Bool?
    public let staticRenditions: WebhookAsset_StaticRenditions?
    public let recordingTimes: [WebhookAsset_RecordingTimes]?
    public let nonStandardInputReasons: WebhookAsset_NonStandardInputReasons?
    public let test: Bool?
    public let ingestType: WebhookAsset_IngestType?
    public let meta: WebhookAsset_Meta?
    public let progress: WebhookAsset_Progress
    public let directives: [WebhookAsset_Directives]?
    public let generateShots: Bool?
    public let shots: WebhookAsset_Shots?

    public init(
        id: String,
        createdAt: Int32,
        status: WebhookAsset_Status,
        duration: Double? = nil,
        maxStoredResolution: WebhookAsset_MaxStoredResolution? = nil,
        resolutionTier: WebhookAsset_ResolutionTier? = nil,
        maxResolutionTier: WebhookAsset_MaxResolutionTier,
        encodingTier: WebhookAsset_EncodingTier,
        videoQuality: WebhookAsset_VideoQuality? = nil,
        maxStoredFrameRate: Double? = nil,
        aspectRatio: String? = nil,
        playbackIds: [WebhookAsset_PlaybackIds]? = nil,
        tracks: [WebhookAsset_Tracks]? = nil,
        errors: WebhookAsset_Errors? = nil,
        uploadId: String? = nil,
        isLive: Bool? = nil,
        passthrough: String? = nil,
        liveStreamId: String? = nil,
        master: WebhookAsset_Master? = nil,
        masterAccess: WebhookAsset_MasterAccess,
        mp4Support: WebhookAsset_Mp4Support? = nil,
        sourceAssetId: String? = nil,
        normalizeAudio: Bool? = nil,
        staticRenditions: WebhookAsset_StaticRenditions? = nil,
        recordingTimes: [WebhookAsset_RecordingTimes]? = nil,
        nonStandardInputReasons: WebhookAsset_NonStandardInputReasons? = nil,
        test: Bool? = nil,
        ingestType: WebhookAsset_IngestType? = nil,
        meta: WebhookAsset_Meta? = nil,
        progress: WebhookAsset_Progress,
        directives: [WebhookAsset_Directives]? = nil,
        generateShots: Bool? = nil,
        shots: WebhookAsset_Shots? = nil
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
