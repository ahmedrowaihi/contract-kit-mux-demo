import Foundation

public protocol AnimatedImagesAPI {
    /// GET /{PLAYBACK_ID}/animated.{EXTENSION}
    func getAnimated(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String?,
        start: Float?,
        end: Float?,
        width: Int?,
        height: Int?,
        fps: Int?,
        options: RequestOptions
    ) async throws -> Data

    /// GET /{PLAYBACK_ID}/animated.{EXTENSION}
    func getAnimatedWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String?,
        start: Float?,
        end: Float?,
        width: Int?,
        height: Int?,
        fps: Int?,
        options: RequestOptions
    ) async throws -> (Data, HTTPURLResponse)
}
