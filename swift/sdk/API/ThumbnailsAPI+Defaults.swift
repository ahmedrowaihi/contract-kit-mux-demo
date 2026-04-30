import Foundation

public extension ThumbnailsAPI {
    /// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
    func getThumbnail(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String? = nil,
        time: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        rotate: GetThumbnail_Param_Rotate? = nil,
        fitMode: GetThumbnail_Param_FitMode? = nil,
        flipV: Bool? = nil,
        flipH: Bool? = nil,
        programTime: Int? = nil,
        latest: Bool? = nil
    ) async throws -> Data {
        return try await self.getThumbnail(PLAYBACKID: PLAYBACKID, EXTENSION: EXTENSION, TOKEN: TOKEN, time: time, width: width, height: height, rotate: rotate, fitMode: fitMode, flipV: flipV, flipH: flipH, programTime: programTime, latest: latest, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
    func getThumbnailWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String? = nil,
        time: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        rotate: GetThumbnail_Param_Rotate? = nil,
        fitMode: GetThumbnail_Param_FitMode? = nil,
        flipV: Bool? = nil,
        flipH: Bool? = nil,
        programTime: Int? = nil,
        latest: Bool? = nil
    ) async throws -> (Data, HTTPURLResponse) {
        return try await self.getThumbnailWithResponse(PLAYBACKID: PLAYBACKID, EXTENSION: EXTENSION, TOKEN: TOKEN, time: time, width: width, height: height, rotate: rotate, fitMode: fitMode, flipV: flipV, flipH: flipH, programTime: programTime, latest: latest, options: RequestOptions())
    }
}
