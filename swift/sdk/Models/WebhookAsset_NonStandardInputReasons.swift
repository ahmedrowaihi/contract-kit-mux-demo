import Foundation

public struct WebhookAsset_NonStandardInputReasons: Codable {
    public let videoCodec: String?
    public let audioCodec: String?
    public let videoGopSize: WebhookAsset_NonStandardInputReasons_VideoGopSize?
    public let videoFrameRate: String?
    public let videoResolution: String?
    public let videoBitrate: WebhookAsset_NonStandardInputReasons_VideoBitrate?
    public let pixelAspectRatio: String?
    public let videoEditList: WebhookAsset_NonStandardInputReasons_VideoEditList?
    public let audioEditList: WebhookAsset_NonStandardInputReasons_AudioEditList?
    public let unexpectedMediaFileParameters: WebhookAsset_NonStandardInputReasons_UnexpectedMediaFileParameters?
    public let unsupportedPixelFormat: String?
    public let unexpectedVideoParameters: String?

    public init(
        videoCodec: String? = nil,
        audioCodec: String? = nil,
        videoGopSize: WebhookAsset_NonStandardInputReasons_VideoGopSize? = nil,
        videoFrameRate: String? = nil,
        videoResolution: String? = nil,
        videoBitrate: WebhookAsset_NonStandardInputReasons_VideoBitrate? = nil,
        pixelAspectRatio: String? = nil,
        videoEditList: WebhookAsset_NonStandardInputReasons_VideoEditList? = nil,
        audioEditList: WebhookAsset_NonStandardInputReasons_AudioEditList? = nil,
        unexpectedMediaFileParameters: WebhookAsset_NonStandardInputReasons_UnexpectedMediaFileParameters? = nil,
        unsupportedPixelFormat: String? = nil,
        unexpectedVideoParameters: String? = nil
    ) {
        self.videoCodec = videoCodec
        self.audioCodec = audioCodec
        self.videoGopSize = videoGopSize
        self.videoFrameRate = videoFrameRate
        self.videoResolution = videoResolution
        self.videoBitrate = videoBitrate
        self.pixelAspectRatio = pixelAspectRatio
        self.videoEditList = videoEditList
        self.audioEditList = audioEditList
        self.unexpectedMediaFileParameters = unexpectedMediaFileParameters
        self.unsupportedPixelFormat = unsupportedPixelFormat
        self.unexpectedVideoParameters = unexpectedVideoParameters
    }

    enum CodingKeys: String, CodingKey {
        case videoCodec = "video_codec"
        case audioCodec = "audio_codec"
        case videoGopSize = "video_gop_size"
        case videoFrameRate = "video_frame_rate"
        case videoResolution = "video_resolution"
        case videoBitrate = "video_bitrate"
        case pixelAspectRatio = "pixel_aspect_ratio"
        case videoEditList = "video_edit_list"
        case audioEditList = "audio_edit_list"
        case unexpectedMediaFileParameters = "unexpected_media_file_parameters"
        case unsupportedPixelFormat = "unsupported_pixel_format"
        case unexpectedVideoParameters = "unexpected_video_parameters"
    }
}
