package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt */
public suspend fun CaptionsAndTranscriptsApi.getVttTextTrack(
    PLAYBACKID: String,
    TRACKID: String,
    TOKEN: String?
): String {
    return this.getVttTextTrack(PLAYBACKID = PLAYBACKID, TRACKID = TRACKID, TOKEN = TOKEN, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt */
public suspend fun CaptionsAndTranscriptsApi.getVttTextTrackWithResponse(
    PLAYBACKID: String,
    TRACKID: String,
    TOKEN: String?
): Pair<String, Response> {
    return this.getVttTextTrackWithResponse(PLAYBACKID = PLAYBACKID, TRACKID = TRACKID, TOKEN = TOKEN, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt */
public suspend fun CaptionsAndTranscriptsApi.getTranscript(
    PLAYBACKID: String,
    TRACKID: String,
    TOKEN: String?
): String {
    return this.getTranscript(PLAYBACKID = PLAYBACKID, TRACKID = TRACKID, TOKEN = TOKEN, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt */
public suspend fun CaptionsAndTranscriptsApi.getTranscriptWithResponse(
    PLAYBACKID: String,
    TRACKID: String,
    TOKEN: String?
): Pair<String, Response> {
    return this.getTranscriptWithResponse(PLAYBACKID = PLAYBACKID, TRACKID = TRACKID, TOKEN = TOKEN, options = RequestOptions())
}
