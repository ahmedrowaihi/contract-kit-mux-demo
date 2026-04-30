package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface DimensionsApi {
    /** GET /data/v1/dimensions */
    suspend fun listDimensions(
        options: RequestOptions
    ): ListDimensionsResponse

    /** GET /data/v1/dimensions */
    suspend fun listDimensionsWithResponse(
        options: RequestOptions
    ): Pair<ListDimensionsResponse, Response>

    /** GET /data/v1/dimensions/{DIMENSION_ID} */
    suspend fun listDimensionValues(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListDimensionValuesResponse

    /** GET /data/v1/dimensions/{DIMENSION_ID} */
    suspend fun listDimensionValuesWithResponse(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListDimensionValuesResponse, Response>

    /** GET /data/v1/dimensions/{DIMENSION_ID}/elements */
    suspend fun listDimensionElements(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        orderBy: ListDimensionElements_Param_OrderBy?,
        orderDirection: ListDimensionElements_Param_OrderDirection?,
        options: RequestOptions
    ): ListDimensionValuesResponse

    /** GET /data/v1/dimensions/{DIMENSION_ID}/elements */
    suspend fun listDimensionElementsWithResponse(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        orderBy: ListDimensionElements_Param_OrderBy?,
        orderDirection: ListDimensionElements_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<ListDimensionValuesResponse, Response>
}
