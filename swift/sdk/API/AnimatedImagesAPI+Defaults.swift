import Foundation

public extension AnimatedImagesAPI {
    /// GET /{PLAYBACK_ID}/animated.{EXTENSION}
    func getAnimated(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String? = nil,
        start: Float? = nil,
        end: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        fps: Int? = nil
    ) async throws -> Data {
        return try await self.getAnimated(PLAYBACKID: PLAYBACKID, EXTENSION: EXTENSION, TOKEN: TOKEN, start: start, end: end, width: width, height: height, fps: fps, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/animated.{EXTENSION}
    func getAnimatedWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String? = nil,
        start: Float? = nil,
        end: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        fps: Int? = nil
    ) async throws -> (Data, HTTPURLResponse) {
        return try await self.getAnimatedWithResponse(PLAYBACKID: PLAYBACKID, EXTENSION: EXTENSION, TOKEN: TOKEN, start: start, end: end, width: width, height: height, fps: fps, options: RequestOptions())
    }
}
