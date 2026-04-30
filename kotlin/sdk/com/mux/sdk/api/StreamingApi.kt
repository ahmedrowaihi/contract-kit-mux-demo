package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface StreamingApi {
    /** GET /{PLAYBACK_ID}.m3u8 */
    suspend fun getHlsManifest(
        PLAYBACKID: String,
        TOKEN: String?,
        redundantStreams: Boolean?,
        rokuTrickPlay: Boolean?,
        defaultSubtitlesLang: String?,
        maxResolution: GetHlsManifest_Param_MaxResolution?,
        minResolution: GetHlsManifest_Param_MinResolution?,
        renditionOrder: GetHlsManifest_Param_RenditionOrder?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        excludePdt: Boolean?,
        options: RequestOptions
    ): String

    /** GET /{PLAYBACK_ID}.m3u8 */
    suspend fun getHlsManifestWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        redundantStreams: Boolean?,
        rokuTrickPlay: Boolean?,
        defaultSubtitlesLang: String?,
        maxResolution: GetHlsManifest_Param_MaxResolution?,
        minResolution: GetHlsManifest_Param_MinResolution?,
        renditionOrder: GetHlsManifest_Param_RenditionOrder?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        excludePdt: Boolean?,
        options: RequestOptions
    ): Pair<String, Response>

    /** GET /{PLAYBACK_ID}/{FILENAME} */
    suspend fun getStaticRendition(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String?,
        options: RequestOptions
    ): ByteArray

    /** GET /{PLAYBACK_ID}/{FILENAME} */
    suspend fun getStaticRenditionWithResponse(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String?,
        options: RequestOptions
    ): Pair<ByteArray, Response>
}
