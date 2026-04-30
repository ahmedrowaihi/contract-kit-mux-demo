import Foundation

public extension CaptionsAndTranscriptsAPI {
    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
    func getVttTextTrack(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil
    ) async throws -> String {
        return try await self.getVttTextTrack(PLAYBACKID: PLAYBACKID, TRACKID: TRACKID, TOKEN: TOKEN, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
    func getVttTextTrackWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil
    ) async throws -> (String, HTTPURLResponse) {
        return try await self.getVttTextTrackWithResponse(PLAYBACKID: PLAYBACKID, TRACKID: TRACKID, TOKEN: TOKEN, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
    func getTranscript(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil
    ) async throws -> String {
        return try await self.getTranscript(PLAYBACKID: PLAYBACKID, TRACKID: TRACKID, TOKEN: TOKEN, options: RequestOptions())
    }

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
    func getTranscriptWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil
    ) async throws -> (String, HTTPURLResponse) {
        return try await self.getTranscriptWithResponse(PLAYBACKID: PLAYBACKID, TRACKID: TRACKID, TOKEN: TOKEN, options: RequestOptions())
    }
}
