import Foundation

public protocol ThumbnailsAPI {
    /// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
    func getThumbnail(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String?,
        time: Float?,
        width: Int?,
        height: Int?,
        rotate: GetThumbnail_Param_Rotate?,
        fitMode: GetThumbnail_Param_FitMode?,
        flipV: Bool?,
        flipH: Bool?,
        programTime: Int?,
        latest: Bool?,
        options: RequestOptions
    ) async throws -> Data

    /// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
    func getThumbnailWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String?,
        time: Float?,
        width: Int?,
        height: Int?,
        rotate: GetThumbnail_Param_Rotate?,
        fitMode: GetThumbnail_Param_FitMode?,
        flipV: Bool?,
        flipH: Bool?,
        programTime: Int?,
        latest: Bool?,
        options: RequestOptions
    ) async throws -> (Data, HTTPURLResponse)
}
