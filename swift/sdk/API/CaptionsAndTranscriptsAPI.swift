import Foundation

public protocol CaptionsAndTranscriptsAPI {
    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
    func getVttTextTrack(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> String

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
    func getVttTextTrackWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> (String, HTTPURLResponse)

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
    func getTranscript(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> String

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
    func getTranscriptWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> (String, HTTPURLResponse)
}
