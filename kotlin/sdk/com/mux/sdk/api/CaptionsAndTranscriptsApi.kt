package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface CaptionsAndTranscriptsApi {
    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt */
    suspend fun getVttTextTrack(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): String

    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt */
    suspend fun getVttTextTrackWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): Pair<String, Response>

    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt */
    suspend fun getTranscript(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): String

    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt */
    suspend fun getTranscriptWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): Pair<String, Response>
}
