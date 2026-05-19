package model

import (
    "myapp/dataStore/postgres"
)

type Course struct {
    Cid        string `json:"cid"`
    Coursename string `json:"coursename"`
}

// Create course
const queryInsertCourse = `INSERT INTO course (cid, coursename) VALUES ($1, $2)`

func (c *Course) Create() error {
    _, err := postgres.Db.Exec(queryInsertCourse, c.Cid, c.Coursename)
    return err
}

// Read one course by ID
const queryGetCourse = `SELECT cid, coursename FROM course WHERE cid = $1`

func (c *Course) Read() error {
    return postgres.Db.QueryRow(queryGetCourse, c.Cid).Scan(&c.Cid, &c.Coursename)
}

// Update course
const queryUpdateCourse = `UPDATE course SET cid = $1, coursename = $2 WHERE cid = $3 RETURNING cid`

func (c *Course) Update(oldCid string) error {
    err := postgres.Db.QueryRow(queryUpdateCourse, c.Cid, c.Coursename, oldCid).Scan(&c.Cid)
    return err
}

// Delete course
const queryDeleteCourse = `DELETE FROM course WHERE cid = $1 RETURNING cid`

func (c *Course) Delete() error {
    err := postgres.Db.QueryRow(queryDeleteCourse, c.Cid).Scan(&c.Cid)
    return err
}

// Get all courses
func GetAllCourses() ([]Course, error) {
    rows, err := postgres.Db.Query("SELECT cid, coursename FROM course ORDER BY cid")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    courses := []Course{}
    for rows.Next() {
        var c Course
        if err := rows.Scan(&c.Cid, &c.Coursename); err != nil {
            return nil, err
        }
        courses = append(courses, c)
    }
    return courses, nil
}