import Foundation

public struct VideoView: Codable {
    public let viewTotalUpscaling: String
    public let prerollAdAssetHostname: String
    public let playerSourceDomain: String
    public let region: String
    public let viewerUserAgent: String
    public let prerollRequested: Bool
    public let pageType: String
    public let startupScore: String
    public let viewSeekDuration: Int64
    public let countryName: String
    public let playerSourceHeight: Int32
    public let longitude: String
    public let bufferingCount: Int64
    public let videoDuration: Int64
    public let playerSourceType: String
    public let city: String
    public let viewId: String
    public let platformDescription: String
    public let videoStartupPrerollRequestTime: Int64
    public let viewerDeviceName: String
    public let videoSeries: String
    public let viewerApplicationName: String
    public let updatedAt: String
    public let viewTotalContentPlaybackTime: Int64
    public let cdn: String
    public let playerInstanceId: String
    public let videoLanguage: String
    public let playerSourceWidth: Int32
    public let playerErrorMessage: String
    public let playerMuxPluginVersion: String
    public let watched: Bool
    public let playbackScore: String
    public let pageUrl: String
    public let metro: String
    public let viewMaxRequestLatency: Int64
    public let requestsForFirstPreroll: Int64
    public let viewTotalDownscaling: String
    public let latitude: String
    public let playerSourceHostName: String
    public let insertedAt: String
    public let viewEnd: String
    public let muxEmbedVersion: String
    public let playerLanguage: String
    public let pageLoadTime: Int64
    public let viewerDeviceCategory: String
    public let videoStartupPrerollLoadTime: Int64
    public let playerVersion: String
    public let watchTime: Int64
    public let playerSourceStreamType: String
    public let prerollAdTagHostname: String
    public let viewerDeviceManufacturer: String
    public let rebufferingScore: String
    public let experimentName: String
    public let viewerOsVersion: String
    public let playerPreload: Bool
    public let bufferingDuration: Int64
    public let playerViewCount: Int64
    public let playerSoftware: String
    public let playerLoadTime: Int64
    public let platformSummary: String
    public let videoEncodingVariant: String
    public let playerWidth: Int32
    public let viewSeekCount: Int64
    public let viewerExperienceScore: String
    public let viewErrorId: Int32
    public let videoVariantName: String
    public let prerollPlayed: Bool
    public let viewerApplicationEngine: String
    public let viewerOsArchitecture: String
    public let playerErrorCode: String
    public let bufferingRate: String
    public let events: [VideoViewEvent]
    public let playerName: String
    public let viewStart: String
    public let viewAverageRequestThroughput: Int64
    public let videoProducer: String
    public let errorTypeId: Int32
    public let muxViewerId: String
    public let videoId: String
    public let continentCode: String
    public let sessionId: String
    public let exitBeforeVideoStart: Bool
    public let videoContentType: String
    public let viewerOsFamily: String
    public let playerPoster: String
    public let viewAverageRequestLatency: Int64
    public let videoVariantId: String
    public let playerSourceDuration: Int64
    public let playerSourceUrl: String
    public let muxApiVersion: String
    public let videoTitle: String
    public let id: String
    public let shortTime: String
    public let rebufferPercentage: String
    public let timeToFirstFrame: Int64
    public let viewerUserId: String
    public let videoStreamType: String
    public let playerStartupTime: Int64
    public let viewerApplicationVersion: String
    public let viewMaxDownscalePercentage: String
    public let viewMaxUpscalePercentage: String
    public let countryCode: String
    public let usedFullscreen: Bool
    public let isp: String
    public let propertyId: Int64
    public let playerAutoplay: Bool
    public let playerHeight: Int32
    public let asn: Int64
    public let asnName: String
    public let qualityScore: String
    public let playerSoftwareVersion: String
    public let playerMuxPluginName: String
    public let subPropertyId: String
    public let playerRemotePlayed: Bool
    public let viewMaxPlayheadPosition: String
    public let viewPlayingTime: String
    public let viewSessionId: String
    public let viewerConnectionType: String
    public let viewerDeviceModel: String
    public let weightedAverageBitrate: Double
    public let custom1: String
    public let custom2: String
    public let custom3: String
    public let custom4: String
    public let custom5: String
    public let custom6: String
    public let custom7: String
    public let custom8: String
    public let custom9: String
    public let custom10: String
    public let liveStreamLatency: Int64
    public let assetId: String
    public let environmentId: String
    public let liveStreamId: String
    public let muxEmbed: String
    public let playbackId: String
    public let playerErrorContext: String?
    public let viewDrmType: String
    public let viewDroppedFrameCount: Int64
    public let viewHasAd: Bool
    public let videoStartupFailure: Bool
    public let adAttemptCount: Int32
    public let adBreakCount: Int32
    public let adBreakErrorCount: Int32
    public let adBreakErrorPercentage: String
    public let adErrorCount: Int32
    public let adErrorPercentage: String
    public let adImpressionCount: Int32
    public let adStartupErrorCount: Int32
    public let adStartupErrorPercentage: String
    public let adExitBeforeStartCount: Int32
    public let adExitBeforeStartPercentage: String
    public let renditionChangeCount: Int32
    public let renditionUpshiftCount: Int32
    public let renditionDownshiftCount: Int32
    public let longResume: Bool
    public let longRebuffering: Bool
    public let playbackFailureErrorTypeId: Int32
    public let playbackBusinessExceptionErrorTypeId: Int32
    public let videoStartupBusinessExceptionErrorTypeId: Int32
    public let playbackFailure: Bool
    public let adPlaybackFailureErrorTypeId: Int32
    public let viewContentStartupTime: Int32
    public let adPrerollStartupTime: Int32
    public let viewDropped: Bool
    public let clientApplicationName: String
    public let clientApplicationVersion: String
    public let videoAffiliate: String
    public let viewerPlan: String
    public let viewerPlanStatus: String
    public let viewerPlanCategory: String
    public let viewDrmLevel: String
    public let videoBrand: String
    public let usedPip: Bool
    public let timeShiftEnabled: Bool
    public let usedCaptions: Bool
    public let videoCodec: String
    public let audioCodec: String
    public let videoDynamicRangeType: String
    public let videoSourceHeightInitial: Int32
    public let videoSourceWidthInitial: Int32
    public let videoSourceBitrateInitial: Int64
    public let videoCodecInitial: String
    public let audioCodecInitial: String
    public let videoSourceFpsInitial: Double
    public let videoDynamicRangeTypeInitial: String
    public let videoSourceFps: Double
    public let videoSourceBitrate: Int64
    public let videoSourceHeight: Int32
    public let videoSourceWidth: Int32
    public let viewCdnEdgePop: String
    public let viewCdnOrigin: String
    public let videoCreatorId: String
    public let videoCdnTrace: [String]

    public init(
        viewTotalUpscaling: String,
        prerollAdAssetHostname: String,
        playerSourceDomain: String,
        region: String,
        viewerUserAgent: String,
        prerollRequested: Bool,
        pageType: String,
        startupScore: String,
        viewSeekDuration: Int64,
        countryName: String,
        playerSourceHeight: Int32,
        longitude: String,
        bufferingCount: Int64,
        videoDuration: Int64,
        playerSourceType: String,
        city: String,
        viewId: String,
        platformDescription: String,
        videoStartupPrerollRequestTime: Int64,
        viewerDeviceName: String,
        videoSeries: String,
        viewerApplicationName: String,
        updatedAt: String,
        viewTotalContentPlaybackTime: Int64,
        cdn: String,
        playerInstanceId: String,
        videoLanguage: String,
        playerSourceWidth: Int32,
        playerErrorMessage: String,
        playerMuxPluginVersion: String,
        watched: Bool,
        playbackScore: String,
        pageUrl: String,
        metro: String,
        viewMaxRequestLatency: Int64,
        requestsForFirstPreroll: Int64,
        viewTotalDownscaling: String,
        latitude: String,
        playerSourceHostName: String,
        insertedAt: String,
        viewEnd: String,
        muxEmbedVersion: String,
        playerLanguage: String,
        pageLoadTime: Int64,
        viewerDeviceCategory: String,
        videoStartupPrerollLoadTime: Int64,
        playerVersion: String,
        watchTime: Int64,
        playerSourceStreamType: String,
        prerollAdTagHostname: String,
        viewerDeviceManufacturer: String,
        rebufferingScore: String,
        experimentName: String,
        viewerOsVersion: String,
        playerPreload: Bool,
        bufferingDuration: Int64,
        playerViewCount: Int64,
        playerSoftware: String,
        playerLoadTime: Int64,
        platformSummary: String,
        videoEncodingVariant: String,
        playerWidth: Int32,
        viewSeekCount: Int64,
        viewerExperienceScore: String,
        viewErrorId: Int32,
        videoVariantName: String,
        prerollPlayed: Bool,
        viewerApplicationEngine: String,
        viewerOsArchitecture: String,
        playerErrorCode: String,
        bufferingRate: String,
        events: [VideoViewEvent],
        playerName: String,
        viewStart: String,
        viewAverageRequestThroughput: Int64,
        videoProducer: String,
        errorTypeId: Int32,
        muxViewerId: String,
        videoId: String,
        continentCode: String,
        sessionId: String,
        exitBeforeVideoStart: Bool,
        videoContentType: String,
        viewerOsFamily: String,
        playerPoster: String,
        viewAverageRequestLatency: Int64,
        videoVariantId: String,
        playerSourceDuration: Int64,
        playerSourceUrl: String,
        muxApiVersion: String,
        videoTitle: String,
        id: String,
        shortTime: String,
        rebufferPercentage: String,
        timeToFirstFrame: Int64,
        viewerUserId: String,
        videoStreamType: String,
        playerStartupTime: Int64,
        viewerApplicationVersion: String,
        viewMaxDownscalePercentage: String,
        viewMaxUpscalePercentage: String,
        countryCode: String,
        usedFullscreen: Bool,
        isp: String,
        propertyId: Int64,
        playerAutoplay: Bool,
        playerHeight: Int32,
        asn: Int64,
        asnName: String,
        qualityScore: String,
        playerSoftwareVersion: String,
        playerMuxPluginName: String,
        subPropertyId: String,
        playerRemotePlayed: Bool,
        viewMaxPlayheadPosition: String,
        viewPlayingTime: String,
        viewSessionId: String,
        viewerConnectionType: String,
        viewerDeviceModel: String,
        weightedAverageBitrate: Double,
        custom1: String,
        custom2: String,
        custom3: String,
        custom4: String,
        custom5: String,
        custom6: String,
        custom7: String,
        custom8: String,
        custom9: String,
        custom10: String,
        liveStreamLatency: Int64,
        assetId: String,
        environmentId: String,
        liveStreamId: String,
        muxEmbed: String,
        playbackId: String,
        playerErrorContext: String? = nil,
        viewDrmType: String,
        viewDroppedFrameCount: Int64,
        viewHasAd: Bool,
        videoStartupFailure: Bool,
        adAttemptCount: Int32,
        adBreakCount: Int32,
        adBreakErrorCount: Int32,
        adBreakErrorPercentage: String,
        adErrorCount: Int32,
        adErrorPercentage: String,
        adImpressionCount: Int32,
        adStartupErrorCount: Int32,
        adStartupErrorPercentage: String,
        adExitBeforeStartCount: Int32,
        adExitBeforeStartPercentage: String,
        renditionChangeCount: Int32,
        renditionUpshiftCount: Int32,
        renditionDownshiftCount: Int32,
        longResume: Bool,
        longRebuffering: Bool,
        playbackFailureErrorTypeId: Int32,
        playbackBusinessExceptionErrorTypeId: Int32,
        videoStartupBusinessExceptionErrorTypeId: Int32,
        playbackFailure: Bool,
        adPlaybackFailureErrorTypeId: Int32,
        viewContentStartupTime: Int32,
        adPrerollStartupTime: Int32,
        viewDropped: Bool,
        clientApplicationName: String,
        clientApplicationVersion: String,
        videoAffiliate: String,
        viewerPlan: String,
        viewerPlanStatus: String,
        viewerPlanCategory: String,
        viewDrmLevel: String,
        videoBrand: String,
        usedPip: Bool,
        timeShiftEnabled: Bool,
        usedCaptions: Bool,
        videoCodec: String,
        audioCodec: String,
        videoDynamicRangeType: String,
        videoSourceHeightInitial: Int32,
        videoSourceWidthInitial: Int32,
        videoSourceBitrateInitial: Int64,
        videoCodecInitial: String,
        audioCodecInitial: String,
        videoSourceFpsInitial: Double,
        videoDynamicRangeTypeInitial: String,
        videoSourceFps: Double,
        videoSourceBitrate: Int64,
        videoSourceHeight: Int32,
        videoSourceWidth: Int32,
        viewCdnEdgePop: String,
        viewCdnOrigin: String,
        videoCreatorId: String,
        videoCdnTrace: [String]
    ) {
        self.viewTotalUpscaling = viewTotalUpscaling
        self.prerollAdAssetHostname = prerollAdAssetHostname
        self.playerSourceDomain = playerSourceDomain
        self.region = region
        self.viewerUserAgent = viewerUserAgent
        self.prerollRequested = prerollRequested
        self.pageType = pageType
        self.startupScore = startupScore
        self.viewSeekDuration = viewSeekDuration
        self.countryName = countryName
        self.playerSourceHeight = playerSourceHeight
        self.longitude = longitude
        self.bufferingCount = bufferingCount
        self.videoDuration = videoDuration
        self.playerSourceType = playerSourceType
        self.city = city
        self.viewId = viewId
        self.platformDescription = platformDescription
        self.videoStartupPrerollRequestTime = videoStartupPrerollRequestTime
        self.viewerDeviceName = viewerDeviceName
        self.videoSeries = videoSeries
        self.viewerApplicationName = viewerApplicationName
        self.updatedAt = updatedAt
        self.viewTotalContentPlaybackTime = viewTotalContentPlaybackTime
        self.cdn = cdn
        self.playerInstanceId = playerInstanceId
        self.videoLanguage = videoLanguage
        self.playerSourceWidth = playerSourceWidth
        self.playerErrorMessage = playerErrorMessage
        self.playerMuxPluginVersion = playerMuxPluginVersion
        self.watched = watched
        self.playbackScore = playbackScore
        self.pageUrl = pageUrl
        self.metro = metro
        self.viewMaxRequestLatency = viewMaxRequestLatency
        self.requestsForFirstPreroll = requestsForFirstPreroll
        self.viewTotalDownscaling = viewTotalDownscaling
        self.latitude = latitude
        self.playerSourceHostName = playerSourceHostName
        self.insertedAt = insertedAt
        self.viewEnd = viewEnd
        self.muxEmbedVersion = muxEmbedVersion
        self.playerLanguage = playerLanguage
        self.pageLoadTime = pageLoadTime
        self.viewerDeviceCategory = viewerDeviceCategory
        self.videoStartupPrerollLoadTime = videoStartupPrerollLoadTime
        self.playerVersion = playerVersion
        self.watchTime = watchTime
        self.playerSourceStreamType = playerSourceStreamType
        self.prerollAdTagHostname = prerollAdTagHostname
        self.viewerDeviceManufacturer = viewerDeviceManufacturer
        self.rebufferingScore = rebufferingScore
        self.experimentName = experimentName
        self.viewerOsVersion = viewerOsVersion
        self.playerPreload = playerPreload
        self.bufferingDuration = bufferingDuration
        self.playerViewCount = playerViewCount
        self.playerSoftware = playerSoftware
        self.playerLoadTime = playerLoadTime
        self.platformSummary = platformSummary
        self.videoEncodingVariant = videoEncodingVariant
        self.playerWidth = playerWidth
        self.viewSeekCount = viewSeekCount
        self.viewerExperienceScore = viewerExperienceScore
        self.viewErrorId = viewErrorId
        self.videoVariantName = videoVariantName
        self.prerollPlayed = prerollPlayed
        self.viewerApplicationEngine = viewerApplicationEngine
        self.viewerOsArchitecture = viewerOsArchitecture
        self.playerErrorCode = playerErrorCode
        self.bufferingRate = bufferingRate
        self.events = events
        self.playerName = playerName
        self.viewStart = viewStart
        self.viewAverageRequestThroughput = viewAverageRequestThroughput
        self.videoProducer = videoProducer
        self.errorTypeId = errorTypeId
        self.muxViewerId = muxViewerId
        self.videoId = videoId
        self.continentCode = continentCode
        self.sessionId = sessionId
        self.exitBeforeVideoStart = exitBeforeVideoStart
        self.videoContentType = videoContentType
        self.viewerOsFamily = viewerOsFamily
        self.playerPoster = playerPoster
        self.viewAverageRequestLatency = viewAverageRequestLatency
        self.videoVariantId = videoVariantId
        self.playerSourceDuration = playerSourceDuration
        self.playerSourceUrl = playerSourceUrl
        self.muxApiVersion = muxApiVersion
        self.videoTitle = videoTitle
        self.id = id
        self.shortTime = shortTime
        self.rebufferPercentage = rebufferPercentage
        self.timeToFirstFrame = timeToFirstFrame
        self.viewerUserId = viewerUserId
        self.videoStreamType = videoStreamType
        self.playerStartupTime = playerStartupTime
        self.viewerApplicationVersion = viewerApplicationVersion
        self.viewMaxDownscalePercentage = viewMaxDownscalePercentage
        self.viewMaxUpscalePercentage = viewMaxUpscalePercentage
        self.countryCode = countryCode
        self.usedFullscreen = usedFullscreen
        self.isp = isp
        self.propertyId = propertyId
        self.playerAutoplay = playerAutoplay
        self.playerHeight = playerHeight
        self.asn = asn
        self.asnName = asnName
        self.qualityScore = qualityScore
        self.playerSoftwareVersion = playerSoftwareVersion
        self.playerMuxPluginName = playerMuxPluginName
        self.subPropertyId = subPropertyId
        self.playerRemotePlayed = playerRemotePlayed
        self.viewMaxPlayheadPosition = viewMaxPlayheadPosition
        self.viewPlayingTime = viewPlayingTime
        self.viewSessionId = viewSessionId
        self.viewerConnectionType = viewerConnectionType
        self.viewerDeviceModel = viewerDeviceModel
        self.weightedAverageBitrate = weightedAverageBitrate
        self.custom1 = custom1
        self.custom2 = custom2
        self.custom3 = custom3
        self.custom4 = custom4
        self.custom5 = custom5
        self.custom6 = custom6
        self.custom7 = custom7
        self.custom8 = custom8
        self.custom9 = custom9
        self.custom10 = custom10
        self.liveStreamLatency = liveStreamLatency
        self.assetId = assetId
        self.environmentId = environmentId
        self.liveStreamId = liveStreamId
        self.muxEmbed = muxEmbed
        self.playbackId = playbackId
        self.playerErrorContext = playerErrorContext
        self.viewDrmType = viewDrmType
        self.viewDroppedFrameCount = viewDroppedFrameCount
        self.viewHasAd = viewHasAd
        self.videoStartupFailure = videoStartupFailure
        self.adAttemptCount = adAttemptCount
        self.adBreakCount = adBreakCount
        self.adBreakErrorCount = adBreakErrorCount
        self.adBreakErrorPercentage = adBreakErrorPercentage
        self.adErrorCount = adErrorCount
        self.adErrorPercentage = adErrorPercentage
        self.adImpressionCount = adImpressionCount
        self.adStartupErrorCount = adStartupErrorCount
        self.adStartupErrorPercentage = adStartupErrorPercentage
        self.adExitBeforeStartCount = adExitBeforeStartCount
        self.adExitBeforeStartPercentage = adExitBeforeStartPercentage
        self.renditionChangeCount = renditionChangeCount
        self.renditionUpshiftCount = renditionUpshiftCount
        self.renditionDownshiftCount = renditionDownshiftCount
        self.longResume = longResume
        self.longRebuffering = longRebuffering
        self.playbackFailureErrorTypeId = playbackFailureErrorTypeId
        self.playbackBusinessExceptionErrorTypeId = playbackBusinessExceptionErrorTypeId
        self.videoStartupBusinessExceptionErrorTypeId = videoStartupBusinessExceptionErrorTypeId
        self.playbackFailure = playbackFailure
        self.adPlaybackFailureErrorTypeId = adPlaybackFailureErrorTypeId
        self.viewContentStartupTime = viewContentStartupTime
        self.adPrerollStartupTime = adPrerollStartupTime
        self.viewDropped = viewDropped
        self.clientApplicationName = clientApplicationName
        self.clientApplicationVersion = clientApplicationVersion
        self.videoAffiliate = videoAffiliate
        self.viewerPlan = viewerPlan
        self.viewerPlanStatus = viewerPlanStatus
        self.viewerPlanCategory = viewerPlanCategory
        self.viewDrmLevel = viewDrmLevel
        self.videoBrand = videoBrand
        self.usedPip = usedPip
        self.timeShiftEnabled = timeShiftEnabled
        self.usedCaptions = usedCaptions
        self.videoCodec = videoCodec
        self.audioCodec = audioCodec
        self.videoDynamicRangeType = videoDynamicRangeType
        self.videoSourceHeightInitial = videoSourceHeightInitial
        self.videoSourceWidthInitial = videoSourceWidthInitial
        self.videoSourceBitrateInitial = videoSourceBitrateInitial
        self.videoCodecInitial = videoCodecInitial
        self.audioCodecInitial = audioCodecInitial
        self.videoSourceFpsInitial = videoSourceFpsInitial
        self.videoDynamicRangeTypeInitial = videoDynamicRangeTypeInitial
        self.videoSourceFps = videoSourceFps
        self.videoSourceBitrate = videoSourceBitrate
        self.videoSourceHeight = videoSourceHeight
        self.videoSourceWidth = videoSourceWidth
        self.viewCdnEdgePop = viewCdnEdgePop
        self.viewCdnOrigin = viewCdnOrigin
        self.videoCreatorId = videoCreatorId
        self.videoCdnTrace = videoCdnTrace
    }

    enum CodingKeys: String, CodingKey {
        case viewTotalUpscaling = "view_total_upscaling"
        case prerollAdAssetHostname = "preroll_ad_asset_hostname"
        case playerSourceDomain = "player_source_domain"
        case region
        case viewerUserAgent = "viewer_user_agent"
        case prerollRequested = "preroll_requested"
        case pageType = "page_type"
        case startupScore = "startup_score"
        case viewSeekDuration = "view_seek_duration"
        case countryName = "country_name"
        case playerSourceHeight = "player_source_height"
        case longitude
        case bufferingCount = "buffering_count"
        case videoDuration = "video_duration"
        case playerSourceType = "player_source_type"
        case city
        case viewId = "view_id"
        case platformDescription = "platform_description"
        case videoStartupPrerollRequestTime = "video_startup_preroll_request_time"
        case viewerDeviceName = "viewer_device_name"
        case videoSeries = "video_series"
        case viewerApplicationName = "viewer_application_name"
        case updatedAt = "updated_at"
        case viewTotalContentPlaybackTime = "view_total_content_playback_time"
        case cdn
        case playerInstanceId = "player_instance_id"
        case videoLanguage = "video_language"
        case playerSourceWidth = "player_source_width"
        case playerErrorMessage = "player_error_message"
        case playerMuxPluginVersion = "player_mux_plugin_version"
        case watched
        case playbackScore = "playback_score"
        case pageUrl = "page_url"
        case metro
        case viewMaxRequestLatency = "view_max_request_latency"
        case requestsForFirstPreroll = "requests_for_first_preroll"
        case viewTotalDownscaling = "view_total_downscaling"
        case latitude
        case playerSourceHostName = "player_source_host_name"
        case insertedAt = "inserted_at"
        case viewEnd = "view_end"
        case muxEmbedVersion = "mux_embed_version"
        case playerLanguage = "player_language"
        case pageLoadTime = "page_load_time"
        case viewerDeviceCategory = "viewer_device_category"
        case videoStartupPrerollLoadTime = "video_startup_preroll_load_time"
        case playerVersion = "player_version"
        case watchTime = "watch_time"
        case playerSourceStreamType = "player_source_stream_type"
        case prerollAdTagHostname = "preroll_ad_tag_hostname"
        case viewerDeviceManufacturer = "viewer_device_manufacturer"
        case rebufferingScore = "rebuffering_score"
        case experimentName = "experiment_name"
        case viewerOsVersion = "viewer_os_version"
        case playerPreload = "player_preload"
        case bufferingDuration = "buffering_duration"
        case playerViewCount = "player_view_count"
        case playerSoftware = "player_software"
        case playerLoadTime = "player_load_time"
        case platformSummary = "platform_summary"
        case videoEncodingVariant = "video_encoding_variant"
        case playerWidth = "player_width"
        case viewSeekCount = "view_seek_count"
        case viewerExperienceScore = "viewer_experience_score"
        case viewErrorId = "view_error_id"
        case videoVariantName = "video_variant_name"
        case prerollPlayed = "preroll_played"
        case viewerApplicationEngine = "viewer_application_engine"
        case viewerOsArchitecture = "viewer_os_architecture"
        case playerErrorCode = "player_error_code"
        case bufferingRate = "buffering_rate"
        case events
        case playerName = "player_name"
        case viewStart = "view_start"
        case viewAverageRequestThroughput = "view_average_request_throughput"
        case videoProducer = "video_producer"
        case errorTypeId = "error_type_id"
        case muxViewerId = "mux_viewer_id"
        case videoId = "video_id"
        case continentCode = "continent_code"
        case sessionId = "session_id"
        case exitBeforeVideoStart = "exit_before_video_start"
        case videoContentType = "video_content_type"
        case viewerOsFamily = "viewer_os_family"
        case playerPoster = "player_poster"
        case viewAverageRequestLatency = "view_average_request_latency"
        case videoVariantId = "video_variant_id"
        case playerSourceDuration = "player_source_duration"
        case playerSourceUrl = "player_source_url"
        case muxApiVersion = "mux_api_version"
        case videoTitle = "video_title"
        case id
        case shortTime = "short_time"
        case rebufferPercentage = "rebuffer_percentage"
        case timeToFirstFrame = "time_to_first_frame"
        case viewerUserId = "viewer_user_id"
        case videoStreamType = "video_stream_type"
        case playerStartupTime = "player_startup_time"
        case viewerApplicationVersion = "viewer_application_version"
        case viewMaxDownscalePercentage = "view_max_downscale_percentage"
        case viewMaxUpscalePercentage = "view_max_upscale_percentage"
        case countryCode = "country_code"
        case usedFullscreen = "used_fullscreen"
        case isp
        case propertyId = "property_id"
        case playerAutoplay = "player_autoplay"
        case playerHeight = "player_height"
        case asn
        case asnName = "asn_name"
        case qualityScore = "quality_score"
        case playerSoftwareVersion = "player_software_version"
        case playerMuxPluginName = "player_mux_plugin_name"
        case subPropertyId = "sub_property_id"
        case playerRemotePlayed = "player_remote_played"
        case viewMaxPlayheadPosition = "view_max_playhead_position"
        case viewPlayingTime = "view_playing_time"
        case viewSessionId = "view_session_id"
        case viewerConnectionType = "viewer_connection_type"
        case viewerDeviceModel = "viewer_device_model"
        case weightedAverageBitrate = "weighted_average_bitrate"
        case custom1 = "custom_1"
        case custom2 = "custom_2"
        case custom3 = "custom_3"
        case custom4 = "custom_4"
        case custom5 = "custom_5"
        case custom6 = "custom_6"
        case custom7 = "custom_7"
        case custom8 = "custom_8"
        case custom9 = "custom_9"
        case custom10 = "custom_10"
        case liveStreamLatency = "live_stream_latency"
        case assetId = "asset_id"
        case environmentId = "environment_id"
        case liveStreamId = "live_stream_id"
        case muxEmbed = "mux_embed"
        case playbackId = "playback_id"
        case playerErrorContext = "player_error_context"
        case viewDrmType = "view_drm_type"
        case viewDroppedFrameCount = "view_dropped_frame_count"
        case viewHasAd = "view_has_ad"
        case videoStartupFailure = "video_startup_failure"
        case adAttemptCount = "ad_attempt_count"
        case adBreakCount = "ad_break_count"
        case adBreakErrorCount = "ad_break_error_count"
        case adBreakErrorPercentage = "ad_break_error_percentage"
        case adErrorCount = "ad_error_count"
        case adErrorPercentage = "ad_error_percentage"
        case adImpressionCount = "ad_impression_count"
        case adStartupErrorCount = "ad_startup_error_count"
        case adStartupErrorPercentage = "ad_startup_error_percentage"
        case adExitBeforeStartCount = "ad_exit_before_start_count"
        case adExitBeforeStartPercentage = "ad_exit_before_start_percentage"
        case renditionChangeCount = "rendition_change_count"
        case renditionUpshiftCount = "rendition_upshift_count"
        case renditionDownshiftCount = "rendition_downshift_count"
        case longResume = "long_resume"
        case longRebuffering = "long_rebuffering"
        case playbackFailureErrorTypeId = "playback_failure_error_type_id"
        case playbackBusinessExceptionErrorTypeId = "playback_business_exception_error_type_id"
        case videoStartupBusinessExceptionErrorTypeId = "video_startup_business_exception_error_type_id"
        case playbackFailure = "playback_failure"
        case adPlaybackFailureErrorTypeId = "ad_playback_failure_error_type_id"
        case viewContentStartupTime = "view_content_startup_time"
        case adPrerollStartupTime = "ad_preroll_startup_time"
        case viewDropped = "view_dropped"
        case clientApplicationName = "client_application_name"
        case clientApplicationVersion = "client_application_version"
        case videoAffiliate = "video_affiliate"
        case viewerPlan = "viewer_plan"
        case viewerPlanStatus = "viewer_plan_status"
        case viewerPlanCategory = "viewer_plan_category"
        case viewDrmLevel = "view_drm_level"
        case videoBrand = "video_brand"
        case usedPip = "used_pip"
        case timeShiftEnabled = "time_shift_enabled"
        case usedCaptions = "used_captions"
        case videoCodec = "video_codec"
        case audioCodec = "audio_codec"
        case videoDynamicRangeType = "video_dynamic_range_type"
        case videoSourceHeightInitial = "video_source_height_initial"
        case videoSourceWidthInitial = "video_source_width_initial"
        case videoSourceBitrateInitial = "video_source_bitrate_initial"
        case videoCodecInitial = "video_codec_initial"
        case audioCodecInitial = "audio_codec_initial"
        case videoSourceFpsInitial = "video_source_fps_initial"
        case videoDynamicRangeTypeInitial = "video_dynamic_range_type_initial"
        case videoSourceFps = "video_source_fps"
        case videoSourceBitrate = "video_source_bitrate"
        case videoSourceHeight = "video_source_height"
        case videoSourceWidth = "video_source_width"
        case viewCdnEdgePop = "view_cdn_edge_pop"
        case viewCdnOrigin = "view_cdn_origin"
        case videoCreatorId = "video_creator_id"
        case videoCdnTrace = "video_cdn_trace"
    }
}
