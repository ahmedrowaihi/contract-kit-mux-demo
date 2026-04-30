package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /{PLAYBACK_ID}/animated.{EXTENSION} */
public suspend fun AnimatedImagesApi.getAnimated(
    PLAYBACKID: String,
    EXTENSION: GetAnimated_Param_EXTENSION,
    TOKEN: String?,
    start: Float?,
    end: Float?,
    width: Int?,
    height: Int?,
    fps: Int?
): ByteArray {
    return this.getAnimated(PLAYBACKID = PLAYBACKID, EXTENSION = EXTENSION, TOKEN = TOKEN, start = start, end = end, width = width, height = height, fps = fps, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/animated.{EXTENSION} */
public suspend fun AnimatedImagesApi.getAnimatedWithResponse(
    PLAYBACKID: String,
    EXTENSION: GetAnimated_Param_EXTENSION,
    TOKEN: String?,
    start: Float?,
    end: Float?,
    width: Int?,
    height: Int?,
    fps: Int?
): Pair<ByteArray, Response> {
    return this.getAnimatedWithResponse(PLAYBACKID = PLAYBACKID, EXTENSION = EXTENSION, TOKEN = TOKEN, start = start, end = end, width = width, height = height, fps = fps, options = RequestOptions())
}
