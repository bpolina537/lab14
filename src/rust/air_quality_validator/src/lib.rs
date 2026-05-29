use pyo3::prelude::*;

#[pyfunction]
fn validate_air_quality_value(parameter: &str, value: f64) -> PyResult<bool> {
    let upper_bound = match parameter {
        "pm25" => 500.0,
        "pm10" => 600.0,
        "no2" => 1000.0,
        "o3" => 1000.0,
        _ => 10000.0,
    };
    Ok(value.is_finite() && value >= -1000.0 && value <= upper_bound)
}

#[pymodule]
fn air_quality_validator(module: &Bound<'_, PyModule>) -> PyResult<()> {
    module.add_function(wrap_pyfunction!(validate_air_quality_value, module)?)?;
    Ok(())
}
