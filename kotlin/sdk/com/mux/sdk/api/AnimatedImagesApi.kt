package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface AnimatedImagesApi {
    /** GET /{PLAYBACK_ID}/animated.{EXTENSION} */
    suspend fun getAnimated(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String?,
        start: Float?,
        end: Float?,
        width: Int?,
        height: Int?,
        fps: Int?,
        options: RequestOptions
    ): ByteArray

    /** GET /{PLAYBACK_ID}/animated.{EXTENSION} */
    suspend fun getAnimatedWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String?,
        start: Float?,
        end: Float?,
        width: Int?,
        height: Int?,
        fps: Int?,
        options: RequestOptions
    ): Pair<ByteArray, Response>
}
