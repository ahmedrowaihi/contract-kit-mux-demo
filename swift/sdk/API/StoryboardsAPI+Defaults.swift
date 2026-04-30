import Foundation

public extension StoryboardsAPI {
    /// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
    func getImageStoryboard(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil
    ) async throws -> Data {
        return try await self.getImageStoryboard(PLAYBACKID: PLAYBACKID, EXTENSION: EXTENSION, TOKEN: TOKEN, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
    func getImageStoryboardWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil
    ) async throws -> (Data, HTTPURLResponse) {
        return try await self.getImageStoryboardWithResponse(PLAYBACKID: PLAYBACKID, EXTENSION: EXTENSION, TOKEN: TOKEN, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/storyboard.vtt
    func getVttStoryboard(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil
    ) async throws -> String {
        return try await self.getVttStoryboard(PLAYBACKID: PLAYBACKID, TOKEN: TOKEN, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/storyboard.vtt
    func getVttStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil
    ) async throws -> (String, HTTPURLResponse) {
        return try await self.getVttStoryboardWithResponse(PLAYBACKID: PLAYBACKID, TOKEN: TOKEN, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/storyboard.json
    func getJsonStoryboard(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        format: GetJsonStoryboard_Param_Format? = nil
    ) async throws -> String {
        return try await self.getJsonStoryboard(PLAYBACKID: PLAYBACKID, TOKEN: TOKEN, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, format: format, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/storyboard.json
    func getJsonStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        format: GetJsonStoryboard_Param_Format? = nil
    ) async throws -> (String, HTTPURLResponse) {
        return try await self.getJsonStoryboardWithResponse(PLAYBACKID: PLAYBACKID, TOKEN: TOKEN, programStartTime: programStartTime, programEndTime: programEndTime, assetStartTime: assetStartTime, assetEndTime: assetEndTime, format: format, options: RequestOptions())
    }
}
