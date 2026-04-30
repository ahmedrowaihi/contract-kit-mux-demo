import Foundation

public protocol StoryboardsAPI {
    /// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
    func getImageStoryboard(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ) async throws -> Data

    /// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
    func getImageStoryboardWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ) async throws -> (Data, HTTPURLResponse)

    /// GET /{PLAYBACK_ID}/storyboard.vtt
    func getVttStoryboard(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ) async throws -> String

    /// GET /{PLAYBACK_ID}/storyboard.vtt
    func getVttStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ) async throws -> (String, HTTPURLResponse)

    /// GET /{PLAYBACK_ID}/storyboard.json
    func getJsonStoryboard(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        format: GetJsonStoryboard_Param_Format?,
        options: RequestOptions
    ) async throws -> String

    /// GET /{PLAYBACK_ID}/storyboard.json
    func getJsonStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        format: GetJsonStoryboard_Param_Format?,
        options: RequestOptions
    ) async throws -> (String, HTTPURLResponse)
}
