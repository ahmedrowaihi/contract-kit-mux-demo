package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface StoryboardsApi {
    /** GET /{PLAYBACK_ID}/storyboard.{EXTENSION} */
    suspend fun getImageStoryboard(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): ByteArray

    /** GET /{PLAYBACK_ID}/storyboard.{EXTENSION} */
    suspend fun getImageStoryboardWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): Pair<ByteArray, Response>

    /** GET /{PLAYBACK_ID}/storyboard.vtt */
    suspend fun getVttStoryboard(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): String

    /** GET /{PLAYBACK_ID}/storyboard.vtt */
    suspend fun getVttStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): Pair<String, Response>

    /** GET /{PLAYBACK_ID}/storyboard.json */
    suspend fun getJsonStoryboard(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        format: GetJsonStoryboard_Param_Format?,
        options: RequestOptions
    ): String

    /** GET /{PLAYBACK_ID}/storyboard.json */
    suspend fun getJsonStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        format: GetJsonStoryboard_Param_Format?,
        options: RequestOptions
    ): Pair<String, Response>
}
